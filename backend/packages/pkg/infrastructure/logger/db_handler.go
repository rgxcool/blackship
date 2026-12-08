package logger

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Entry is one log record on its way to the app_log table.
type Entry struct {
	Time       time.Time
	Level      string // DEBUG, INFO, WARN or ERROR
	LevelNo    int    // slog level value (-4, 0, 4, 8) so the DB can filter with >=
	Message    string
	Error      string
	Attributes []byte // JSON object
	Source     string // "dir/file.go:42"
	Env        string
}

// sensitiveKeys are masked before anything is written to the database.
var sensitiveKeys = []string{
	"password", "passwd", "secret", "token", "authorization",
	"api_key", "apikey", "cookie", "certificate", "private_key",
}

const redacted = "[REDACTED]"

func isSensitive(key string) bool {
	k := strings.ToLower(key)
	for _, s := range sensitiveKeys {
		if strings.Contains(k, s) {
			return true
		}
	}
	return false
}

// levelName folds any slog level (including custom ones) into the four
// names the app_log CHECK constraint allows.
func levelName(l slog.Level) string {
	switch {
	case l >= slog.LevelError:
		return "ERROR"
	case l >= slog.LevelWarn:
		return "WARN"
	case l >= slog.LevelInfo:
		return "INFO"
	default:
		return "DEBUG"
	}
}

func levelNumber(l slog.Level) int {
	switch {
	case l >= slog.LevelError:
		return int(slog.LevelError)
	case l >= slog.LevelWarn:
		return int(slog.LevelWarn)
	case l >= slog.LevelInfo:
		return int(slog.LevelInfo)
	default:
		return int(slog.LevelDebug)
	}
}

// dbHandler is a slog.Handler that turns records into Entry values and
// hands them to a queue. It never blocks the caller and never touches the DB.
type dbHandler struct {
	enqueue func(Entry)
	min     slog.Level
	env     string
	groups  []string
	attrs   []groupedAttr
}

type groupedAttr struct {
	groups []string
	attr   slog.Attr
}

func newDBHandler(enqueue func(Entry), min slog.Level, env string) *dbHandler {
	return &dbHandler{enqueue: enqueue, min: min, env: env}
}

func (h *dbHandler) Enabled(_ context.Context, l slog.Level) bool { return l >= h.min }

func (h *dbHandler) Handle(_ context.Context, r slog.Record) error {
	attrs := map[string]any{}
	var errText string

	add := func(groups []string, a slog.Attr) {
		if len(groups) == 0 && (a.Key == "error" || a.Key == "err") && errText == "" {
			if s, ok := errorText(a.Value); ok {
				errText = s
				return
			}
		}
		addAttr(attrs, groups, a)
	}
	for _, ga := range h.attrs {
		add(ga.groups, ga.attr)
	}
	r.Attrs(func(a slog.Attr) bool {
		add(h.groups, a)
		return true
	})

	payload, err := json.Marshal(attrs)
	if err != nil {
		payload = []byte(`{"_marshal_error":"attributes could not be encoded"}`)
	}

	h.enqueue(Entry{
		Time:       r.Time,
		Level:      levelName(r.Level),
		LevelNo:    levelNumber(r.Level),
		Message:    r.Message,
		Error:      errText,
		Attributes: payload,
		Source:     sourceOf(r.PC),
		Env:        h.env,
	})
	return nil
}

func (h *dbHandler) WithAttrs(as []slog.Attr) slog.Handler {
	c := *h
	c.attrs = append([]groupedAttr(nil), h.attrs...)
	for _, a := range as {
		c.attrs = append(c.attrs, groupedAttr{groups: h.groups, attr: a})
	}
	return &c
}

func (h *dbHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	c := *h
	c.groups = append(append([]string(nil), h.groups...), name)
	return &c
}

func errorText(v slog.Value) (string, bool) {
	v = v.Resolve()
	if v.Kind() != slog.KindAny {
		return "", false
	}
	if err, ok := v.Any().(error); ok && err != nil {
		return err.Error(), true
	}
	return "", false
}

// addAttr stores a (possibly grouped) attribute in m under its group path.
func addAttr(m map[string]any, groups []string, a slog.Attr) {
	a.Value = a.Value.Resolve()
	if a.Equal(slog.Attr{}) {
		return
	}
	if a.Value.Kind() == slog.KindGroup {
		sub := a.Value.Group()
		path := groups
		if a.Key != "" {
			path = append(append([]string(nil), groups...), a.Key)
		}
		for _, s := range sub {
			addAttr(m, path, s)
		}
		return
	}

	target := m
	for _, g := range groups {
		next, ok := target[g].(map[string]any)
		if !ok {
			next = map[string]any{}
			target[g] = next
		}
		target = next
	}
	if isSensitive(a.Key) {
		target[a.Key] = redacted
		return
	}
	target[a.Key] = plainValue(a.Value)
}

func plainValue(v slog.Value) any {
	switch v.Kind() {
	case slog.KindString:
		return v.String()
	case slog.KindInt64:
		return v.Int64()
	case slog.KindUint64:
		return v.Uint64()
	case slog.KindFloat64:
		return v.Float64()
	case slog.KindBool:
		return v.Bool()
	case slog.KindDuration:
		return v.Duration().String()
	case slog.KindTime:
		return v.Time().Format(time.RFC3339Nano)
	default:
		x := v.Any()
		switch t := x.(type) {
		case nil:
			return nil
		case error:
			return t.Error()
		case fmt.Stringer:
			return t.String()
		case []error:
			out := make([]string, 0, len(t))
			for _, e := range t {
				if e != nil {
					out = append(out, e.Error())
				}
			}
			return out
		}
		if _, err := json.Marshal(x); err != nil {
			return fmt.Sprint(x)
		}
		return x
	}
}

func sourceOf(pc uintptr) string {
	if pc == 0 {
		return ""
	}
	frames := runtime.CallersFrames([]uintptr{pc})
	f, _ := frames.Next()
	if f.File == "" {
		return ""
	}
	return fmt.Sprintf("%s/%s:%d", filepath.Base(filepath.Dir(f.File)), filepath.Base(f.File), f.Line)
}

// fanoutHandler sends each record to every handler that wants it.
type fanoutHandler []slog.Handler

func (f fanoutHandler) Enabled(ctx context.Context, l slog.Level) bool {
	for _, h := range f {
		if h.Enabled(ctx, l) {
			return true
		}
	}
	return false
}

func (f fanoutHandler) Handle(ctx context.Context, r slog.Record) error {
	var errs []error
	for _, h := range f {
		if h.Enabled(ctx, r.Level) {
			if err := h.Handle(ctx, r.Clone()); err != nil {
				errs = append(errs, err)
			}
		}
	}
	return errors.Join(errs...)
}

func (f fanoutHandler) WithAttrs(as []slog.Attr) slog.Handler {
	out := make(fanoutHandler, len(f))
	for i, h := range f {
		out[i] = h.WithAttrs(as)
	}
	return out
}

func (f fanoutHandler) WithGroup(name string) slog.Handler {
	out := make(fanoutHandler, len(f))
	for i, h := range f {
		out[i] = h.WithGroup(name)
	}
	return out
}

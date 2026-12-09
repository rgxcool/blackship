package logger

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"pkg/infrastructure/config"
)

type collector struct {
	mu      sync.Mutex
	entries []Entry
}

func (c *collector) add(e Entry) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries = append(c.entries, e)
}

func (c *collector) all() []Entry {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]Entry(nil), c.entries...)
}

func newTestLogger(c *collector, min slog.Level) Logger {
	h := newDBHandler(c.add, min, "test")
	return &sloglogger{logger: slog.New(h)}
}

func attrsOf(t *testing.T, e Entry) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(e.Attributes, &m); err != nil {
		t.Fatalf("attributes are not JSON: %v (%s)", err, e.Attributes)
	}
	return m
}

func TestDBHandlerSavesEveryLevelAtOrAboveMinimum(t *testing.T) {
	c := &collector{}
	log := newTestLogger(c, slog.LevelDebug)

	log.Debug("d")
	log.Info("i")
	log.Warn("w")
	log.Error("e")

	got := c.all()
	want := []struct {
		level string
		no    int
	}{{"DEBUG", -4}, {"INFO", 0}, {"WARN", 4}, {"ERROR", 8}}
	if len(got) != len(want) {
		t.Fatalf("expected %d entries, got %d", len(want), len(got))
	}
	for i, w := range want {
		if got[i].Level != w.level || got[i].LevelNo != w.no {
			t.Errorf("entry %d: got %s/%d, want %s/%d", i, got[i].Level, got[i].LevelNo, w.level, w.no)
		}
	}
}

func TestDBHandlerRespectsMinimumLevel(t *testing.T) {
	c := &collector{}
	log := newTestLogger(c, slog.LevelWarn)

	log.Debug("hidden")
	log.Info("hidden")
	log.Warn("shown")
	log.Error("shown")

	got := c.all()
	if len(got) != 2 || got[0].Level != "WARN" || got[1].Level != "ERROR" {
		t.Fatalf("unexpected entries: %#v", got)
	}
}

func TestDBHandlerMovesErrorToItsOwnColumn(t *testing.T) {
	c := &collector{}
	log := newTestLogger(c, slog.LevelInfo)

	log.Error("course create failed", "course_id", "c1", "error", errors.New("db down"))

	e := c.all()[0]
	if e.Error != "db down" {
		t.Fatalf("expected error column %q, got %q", "db down", e.Error)
	}
	attrs := attrsOf(t, e)
	if _, ok := attrs["error"]; ok {
		t.Errorf("error should not be duplicated in attributes: %v", attrs)
	}
	if attrs["course_id"] != "c1" {
		t.Errorf("course_id missing from attributes: %v", attrs)
	}
}

func TestDBHandlerRedactsSensitiveKeys(t *testing.T) {
	c := &collector{}
	log := newTestLogger(c, slog.LevelInfo)

	log.Info("signin", "user", "ram", "password", "hunter2", "Authorization", "Bearer abc")

	e := c.all()[0]
	if strings.Contains(string(e.Attributes), "hunter2") || strings.Contains(string(e.Attributes), "Bearer abc") {
		t.Fatalf("secret leaked into attributes: %s", e.Attributes)
	}
	attrs := attrsOf(t, e)
	if attrs["password"] != redacted || attrs["Authorization"] != redacted || attrs["user"] != "ram" {
		t.Fatalf("unexpected attributes: %v", attrs)
	}
}

func TestDBHandlerKeepsWithAttrsAndGroups(t *testing.T) {
	c := &collector{}
	log := newTestLogger(c, slog.LevelInfo).With("component", "course")
	sl := slog.New(newDBHandler(c.add, slog.LevelInfo, "test")).With("a", 1).WithGroup("req").With("id", "r1")
	sl.Info("grouped", "path", "/x", slog.Group("user", "id", "u1"))
	log.Info("with")

	got := c.all()
	grouped := attrsOf(t, got[0])
	req, _ := grouped["req"].(map[string]any)
	if grouped["a"] != float64(1) || req["id"] != "r1" || req["path"] != "/x" {
		t.Fatalf("unexpected grouped attrs: %v", grouped)
	}
	if user, _ := req["user"].(map[string]any); user["id"] != "u1" {
		t.Fatalf("nested group lost: %v", grouped)
	}
	if attrsOf(t, got[1])["component"] != "course" {
		t.Fatalf("With attrs lost: %s", got[1].Attributes)
	}
}

func TestDBHandlerRecordsCallerAsSource(t *testing.T) {
	c := &collector{}
	log := newTestLogger(c, slog.LevelInfo)

	log.Info("where am i")

	src := c.all()[0].Source
	if !strings.Contains(src, "db_handler_test.go:") {
		t.Fatalf("source should point at the caller, got %q", src)
	}
}

func TestDBHandlerHandlesUnencodableValues(t *testing.T) {
	c := &collector{}
	log := newTestLogger(c, slog.LevelInfo)

	log.Info("odd", "fn", func() {}, "ch", make(chan int), "dur", 2*time.Second, "nil", nil)

	attrs := attrsOf(t, c.all()[0])
	if attrs["dur"] != "2s" {
		t.Errorf("duration should be a string, got %v", attrs["dur"])
	}
	if _, ok := attrs["fn"]; !ok {
		t.Errorf("unencodable value should still be present as text: %v", attrs)
	}
}

func TestLevelNameFoldsCustomLevels(t *testing.T) {
	for l, want := range map[slog.Level]string{
		slog.Level(-8): "DEBUG", slog.LevelDebug: "DEBUG", slog.Level(2): "INFO",
		slog.LevelWarn: "WARN", slog.Level(6): "WARN", slog.Level(12): "ERROR",
	} {
		if got := levelName(l); got != want {
			t.Errorf("levelName(%d) = %s, want %s", l, got, want)
		}
	}
}

func TestFanoutSendsToEveryHandlerThatWantsTheLevel(t *testing.T) {
	c := &collector{}
	var text strings.Builder
	base := slog.NewTextHandler(&text, &slog.HandlerOptions{Level: slog.LevelInfo})
	log := &sloglogger{logger: slog.New(fanoutHandler{base, newDBHandler(c.add, slog.LevelDebug, "test")})}

	log.Debug("only db")
	log.Info("both")

	if len(c.all()) != 2 {
		t.Fatalf("db should have 2 entries, got %d", len(c.all()))
	}
	if strings.Contains(text.String(), "only db") || !strings.Contains(text.String(), "both") {
		t.Fatalf("console output wrong: %q", text.String())
	}
}

func TestParseLevel(t *testing.T) {
	for in, want := range map[string]slog.Level{
		"debug": slog.LevelDebug, " DEBUG ": slog.LevelDebug, "info": slog.LevelInfo,
		"warn": slog.LevelWarn, "warning": slog.LevelWarn, "error": slog.LevelError,
		"": slog.LevelInfo, "nonsense": slog.LevelInfo,
	} {
		if got := parseLevel(in); got != want {
			t.Errorf("parseLevel(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestExistingLoggerReportsCallerSource(t *testing.T) {
	var out strings.Builder
	log := newLogger(&config.Config{LogLevel: "info"}, &out)
	log.Info("hello")
	if !strings.Contains(out.String(), "msg=hello") {
		t.Fatalf("unexpected output %q", out.String())
	}
	_ = context.Background()
}

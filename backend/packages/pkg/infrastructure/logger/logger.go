package logger

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"pkg/infrastructure/config"
)

type sloglogger struct {
	logger *slog.Logger
}

type dailyFileWriter struct {
	mu     sync.Mutex
	logDir string
	file   *os.File
	date   string
	now    func() time.Time
}

// New builds a console + daily-file logger. Use NewWithDB to also save to the database.
func New(cfg *config.Config) Logger {
	return newLogger(cfg, openOutput(cfg))
}

// openOutput returns stdout plus the daily log file, or stdout alone if the file is unavailable.
func openOutput(cfg *config.Config) io.Writer {
	logDirectory := "logs"
	if cfg != nil && cfg.LogDir != "" {
		logDirectory = cfg.LogDir
	}
	if err := os.MkdirAll(logDirectory, 0750); err != nil {
		fmt.Fprintf(os.Stderr, "logger: unable to create log directory %q: %v\n", logDirectory, err)
		return os.Stdout
	}

	fileWriter, err := newDailyFileWriter(logDirectory)
	if err != nil {
		fmt.Fprintf(os.Stderr, "logger: unable to open daily log file in %q: %v\n", logDirectory, err)
		return os.Stdout
	}
	return io.MultiWriter(os.Stdout, fileWriter)
}

func newDailyFileWriter(logDirectory string) (*dailyFileWriter, error) {
	return newDailyFileWriterWithClock(logDirectory, time.Now)
}

func newDailyFileWriterWithClock(logDirectory string, now func() time.Time) (*dailyFileWriter, error) {
	writer := &dailyFileWriter{logDir: logDirectory, now: now}
	if err := writer.rotate(); err != nil {
		return nil, err
	}
	return writer, nil
}

func (w *dailyFileWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if err := w.rotate(); err != nil {
		return 0, err
	}
	return w.file.Write(p)
}

func (w *dailyFileWriter) rotate() error {
	date := w.now().Format("2006-01-02")
	if w.file != nil && w.date == date {
		return nil
	}

	fileName := "app-" + date + ".log"
	file, err := os.OpenFile(filepath.Join(w.logDir, fileName), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}

	previousFile := w.file
	w.file = file
	w.date = date
	if previousFile != nil {
		_ = previousFile.Close()
	}
	return nil
}

// parseLevel maps a LOG_LEVEL style string to a slog level. Unknown values mean info.
func parseLevel(value string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// newBaseHandler is the console/file handler: JSON in production, text elsewhere.
func newBaseHandler(cfg *config.Config, output io.Writer) slog.Handler {
	level := slog.LevelInfo
	environment := ""
	if cfg != nil {
		level = parseLevel(cfg.LogLevel)
		environment = cfg.AppEnv
	}

	options := &slog.HandlerOptions{Level: level}
	if strings.EqualFold(environment, "production") {
		return slog.NewJSONHandler(output, options)
	}
	return slog.NewTextHandler(output, options)
}

func newLogger(cfg *config.Config, output io.Writer) Logger {
	return &sloglogger{logger: slog.New(newBaseHandler(cfg, output))}
}

// log sends one record to the handler. It records the caller's file and line
// (not this file's) so the "source" saved in the database is useful.
func (l *sloglogger) log(level slog.Level, msg string, args []any) {
	ctx := context.Background()
	if !l.logger.Enabled(ctx, level) {
		return
	}
	var pcs [1]uintptr
	runtime.Callers(3, pcs[:]) // skip Callers, log and the level method
	r := slog.NewRecord(time.Now(), level, msg, pcs[0])
	r.Add(args...)
	_ = l.logger.Handler().Handle(ctx, r)
}

func (l *sloglogger) Debug(msg string, args ...any) { l.log(slog.LevelDebug, msg, args) }
func (l *sloglogger) Info(msg string, args ...any)  { l.log(slog.LevelInfo, msg, args) }
func (l *sloglogger) Warn(msg string, args ...any)  { l.log(slog.LevelWarn, msg, args) }
func (l *sloglogger) Error(msg string, args ...any) { l.log(slog.LevelError, msg, args) }

// With returns a logger that adds args to every record, e.g. log.With("component", "course").
func (l *sloglogger) With(args ...any) Logger {
	return &sloglogger{logger: l.logger.With(args...)}
}

type Logger interface {
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
	Error(msg string, args ...any)
	Debug(msg string, args ...any)
	With(args ...any) Logger
}

var _ Logger = (*sloglogger)(nil)

type nopLogger struct{}

func (nopLogger) Info(string, ...any)  {}
func (nopLogger) Warn(string, ...any)  {}
func (nopLogger) Error(string, ...any) {}
func (nopLogger) Debug(string, ...any) {}
func (n nopLogger) With(...any) Logger { return n }

func NewNop() Logger {
	return nopLogger{}
}

func NewLogger(cfg *config.Config) Logger {
	return New(cfg)
}

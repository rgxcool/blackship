package logger

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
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

func New(cfg *config.Config) Logger {
	logDirectory := "logs"
	if cfg != nil && cfg.LogDir != "" {
		logDirectory = cfg.LogDir
	}
	if err := os.MkdirAll(logDirectory, 0750); err != nil {
		fmt.Fprintf(os.Stderr, "logger: unable to create log directory %q: %v\n", logDirectory, err)
		return newLogger(cfg, os.Stdout)
	}

	fileWriter, err := newDailyFileWriter(logDirectory)
	if err != nil {
		fmt.Fprintf(os.Stderr, "logger: unable to open daily log file in %q: %v\n", logDirectory, err)
		return newLogger(cfg, os.Stdout)
	}

	return newLogger(cfg, io.MultiWriter(os.Stdout, fileWriter))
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

func newLogger(cfg *config.Config, output io.Writer) Logger {
	level := slog.LevelInfo
	environment := ""
	if cfg != nil {
		switch strings.ToLower(strings.TrimSpace(cfg.LogLevel)) {
		case "debug":
			level = slog.LevelDebug
		case "warn", "warning":
			level = slog.LevelWarn
		case "error":
			level = slog.LevelError
		}
		environment = cfg.AppEnv
	}

	options := &slog.HandlerOptions{Level: level}
	var handler slog.Handler
	if strings.EqualFold(environment, "production") {
		handler = slog.NewJSONHandler(output, options)
	} else {
		handler = slog.NewTextHandler(output, options)
	}

	return &sloglogger{logger: slog.New(handler)}
}

func (l *sloglogger) Warn(msg string, args ...any) {
	l.logger.Warn(msg, args...)
}

func (l *sloglogger) Debug(msg string, args ...any) {
	l.logger.Debug(msg, args...)
}

func (l *sloglogger) Info(msg string, args ...any) {
	l.logger.Info(msg, args...)
}

func (l *sloglogger) Error(msg string, args ...any) {
	l.logger.Error(msg, args...)
}

type Logger interface {
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
	Error(msg string, args ...any)
	Debug(msg string, args ...any)
}

var _ Logger = (*sloglogger)(nil)

type nopLogger struct{}

func (nopLogger) Info(string, ...any)  {}
func (nopLogger) Warn(string, ...any)  {}
func (nopLogger) Error(string, ...any) {}
func (nopLogger) Debug(string, ...any) {}

func NewNop() Logger {
	return nopLogger{}
}

func NewLogger(cfg *config.Config) Logger {
	return New(cfg)
}

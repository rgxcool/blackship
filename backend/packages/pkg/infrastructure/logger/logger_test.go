package logger

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"pkg/infrastructure/config"
)

func TestNewUsesConfiguredOutputFormat(t *testing.T) {
	tests := []struct {
		name        string
		environment string
		jsonOutput  bool
	}{
		{name: "production", environment: "production", jsonOutput: true},
		{name: "development", environment: "development"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var output bytes.Buffer
			log := newLogger(&config.Config{AppEnv: tt.environment, LogLevel: "info"}, &output)
			log.Info("course created", "course_id", "course-1")

			if tt.jsonOutput {
				var record map[string]any
				if err := json.Unmarshal(output.Bytes(), &record); err != nil {
					t.Fatalf("expected JSON output, got %q: %v", output.String(), err)
				}
				if record["msg"] != "course created" || record["course_id"] != "course-1" {
					t.Fatalf("unexpected log record: %#v", record)
				}
				return
			}

			if !strings.Contains(output.String(), "msg=\"course created\"") {
				t.Fatalf("expected text output, got %q", output.String())
			}
		})
	}
}

func TestNewFiltersBelowConfiguredLevel(t *testing.T) {
	var output bytes.Buffer
	log := newLogger(&config.Config{LogLevel: "info"}, &output)

	log.Debug("hidden")
	log.Info("visible")

	if strings.Contains(output.String(), "hidden") {
		t.Fatalf("debug message should be filtered, got %q", output.String())
	}
	if !strings.Contains(output.String(), "visible") {
		t.Fatalf("info message should be logged, got %q", output.String())
	}
}

func TestNewWritesDailyLogFile(t *testing.T) {
	logDirectory := t.TempDir()
	date := time.Now().Format("2006-01-02")
	log := New(&config.Config{AppEnv: "development", LogLevel: "info", LogDir: logDirectory})
	log.Info("persisted log message")

	entries, err := os.ReadDir(logDirectory)
	if err != nil {
		t.Fatalf("read log directory: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected one daily log file, got %d", len(entries))
	}
	fileName := entries[0].Name()
	if expected := "app-" + date + ".log"; fileName != expected {
		t.Fatalf("expected daily log file %q, got %q", expected, fileName)
	}

	contents, err := os.ReadFile(filepath.Join(logDirectory, fileName))
	if err != nil {
		t.Fatalf("read log file: %v", err)
	}
	if !strings.Contains(string(contents), "persisted log message") || !strings.Contains(string(contents), "time=") {
		t.Fatalf("expected timestamped log record in file, got %q", contents)
	}
}

func TestDailyFileWriterAppendsAndRotatesByDate(t *testing.T) {
	logDirectory := t.TempDir()
	currentDate := time.Date(2026, time.December, 8, 23, 59, 0, 0, time.Local)
	writer, err := newDailyFileWriterWithClock(logDirectory, func() time.Time { return currentDate })
	if err != nil {
		t.Fatalf("create daily file writer: %v", err)
	}

	if _, err := writer.Write([]byte("first entry\n")); err != nil {
		t.Fatalf("write first entry: %v", err)
	}
	if _, err := writer.Write([]byte("same day entry\n")); err != nil {
		t.Fatalf("write same-day entry: %v", err)
	}

	currentDate = currentDate.AddDate(0, 0, 1)
	if _, err := writer.Write([]byte("next day entry\n")); err != nil {
		t.Fatalf("write next-day entry: %v", err)
	}

	for date, wantContents := range map[string]string{
		"2026-12-08": "first entry\nsame day entry\n",
		"2026-12-09": "next day entry\n",
	} {
		fileName := filepath.Join(logDirectory, "app-"+date+".log")
		contents, err := os.ReadFile(fileName)
		if err != nil {
			t.Fatalf("read %s: %v", fileName, err)
		}
		if string(contents) != wantContents {
			t.Errorf("unexpected contents in %s: got %q, want %q", fileName, contents, wantContents)
		}
	}
}

package logger

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

type recordingSink struct {
	mu      sync.Mutex
	batches [][]Entry
	err     error
	block   chan struct{}
}

func (s *recordingSink) write(_ context.Context, b []Entry) error {
	if s.block != nil {
		<-s.block
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.batches = append(s.batches, append([]Entry(nil), b...))
	return s.err
}

func (s *recordingSink) total() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, b := range s.batches {
		n += len(b)
	}
	return n
}

func TestWriterFlushesQueuedEntriesOnClose(t *testing.T) {
	s := &recordingSink{}
	w := newDBWriter(s.write, 100, 50, time.Hour)

	for i := 0; i < 10; i++ {
		w.Enqueue(Entry{Message: "m", Level: "INFO"})
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := w.Close(ctx); err != nil {
		t.Fatalf("close: %v", err)
	}
	if s.total() != 10 {
		t.Fatalf("expected 10 entries saved, got %d", s.total())
	}
}

func TestWriterBatchesBySize(t *testing.T) {
	s := &recordingSink{}
	w := newDBWriter(s.write, 100, 5, time.Hour)
	for i := 0; i < 10; i++ {
		w.Enqueue(Entry{Message: "m"})
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = w.Close(ctx)

	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.batches) != 2 || len(s.batches[0]) != 5 {
		t.Fatalf("expected two batches of 5, got %d batches", len(s.batches))
	}
}

func TestWriterFlushesOnInterval(t *testing.T) {
	s := &recordingSink{}
	w := newDBWriter(s.write, 100, 50, 20*time.Millisecond)
	w.Enqueue(Entry{Message: "m"})

	deadline := time.Now().Add(2 * time.Second)
	for s.total() == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if s.total() != 1 {
		t.Fatalf("entry was not flushed by the timer")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_ = w.Close(ctx)
}

func TestWriterDropsInsteadOfBlockingWhenFull(t *testing.T) {
	s := &recordingSink{block: make(chan struct{})}
	w := newDBWriter(s.write, 2, 1, time.Hour)

	done := make(chan struct{})
	go func() {
		for i := 0; i < 50; i++ {
			w.Enqueue(Entry{Message: "m"})
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Enqueue blocked on a full queue")
	}
	if w.Dropped() == 0 {
		t.Fatal("expected dropped entries to be counted")
	}
	close(s.block)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = w.Close(ctx)
}

func TestWriterSurvivesSinkErrorsAndIgnoresLateEntries(t *testing.T) {
	s := &recordingSink{err: errors.New("db down")}
	w := newDBWriter(s.write, 10, 1, time.Hour)
	w.Enqueue(Entry{Message: "a"})
	w.Enqueue(Entry{Message: "b"})

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := w.Close(ctx); err != nil {
		t.Fatalf("close: %v", err)
	}
	w.Enqueue(Entry{Message: "after close"}) // must not panic
	if s.total() != 2 {
		t.Fatalf("expected both entries attempted, got %d", s.total())
	}
}

func TestWriterCloseHonoursContext(t *testing.T) {
	s := &recordingSink{block: make(chan struct{})}
	w := newDBWriter(s.write, 10, 1, time.Hour)
	w.Enqueue(Entry{Message: "stuck"})

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if err := w.Close(ctx); err == nil {
		t.Fatal("expected context error while the sink is blocked")
	}
	close(s.block)
}

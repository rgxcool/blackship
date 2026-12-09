package logger

import (
	"context"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

const (
	defaultQueueSize  = 4096
	defaultBatchSize  = 100
	defaultFlushEvery = time.Second
	flushTimeout      = 5 * time.Second
	warnEvery         = 30 * time.Second
)

// batchSink stores a batch of entries. It must be safe to call from one goroutine.
type batchSink func(ctx context.Context, batch []Entry) error

// dbWriter queues entries and writes them in batches from a single goroutine.
// Enqueue never blocks: when the queue is full the entry is dropped and counted.
// Problems are reported on stderr, never through the logger (that would loop).
type dbWriter struct {
	sink       batchSink
	ch         chan Entry
	batchSize  int
	flushEvery time.Duration

	mu     sync.RWMutex
	closed bool
	done   chan struct{}

	dropped  atomic.Int64
	lastWarn time.Time
}

func newDBWriter(sink batchSink, queueSize, batchSize int, flushEvery time.Duration) *dbWriter {
	if queueSize <= 0 {
		queueSize = defaultQueueSize
	}
	if batchSize <= 0 {
		batchSize = defaultBatchSize
	}
	if flushEvery <= 0 {
		flushEvery = defaultFlushEvery
	}
	w := &dbWriter{
		sink:       sink,
		ch:         make(chan Entry, queueSize),
		batchSize:  batchSize,
		flushEvery: flushEvery,
		done:       make(chan struct{}),
	}
	go w.run()
	return w
}

func (w *dbWriter) Enqueue(e Entry) {
	w.mu.RLock()
	defer w.mu.RUnlock()
	if w.closed {
		return
	}
	select {
	case w.ch <- e:
	default:
		w.dropped.Add(1)
	}
}

// Dropped returns how many entries were discarded because the queue was full.
func (w *dbWriter) Dropped() int64 { return w.dropped.Load() }

// Close stops accepting entries, writes what is queued and waits for the
// worker, or until ctx ends.
func (w *dbWriter) Close(ctx context.Context) error {
	w.mu.Lock()
	if !w.closed {
		w.closed = true
		close(w.ch)
	}
	w.mu.Unlock()

	select {
	case <-w.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (w *dbWriter) run() {
	defer close(w.done)

	batch := make([]Entry, 0, w.batchSize)
	ticker := time.NewTicker(w.flushEvery)
	defer ticker.Stop()

	flush := func() {
		if len(batch) == 0 {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), flushTimeout)
		err := w.sink(ctx, batch)
		cancel()
		if err != nil {
			w.warn(fmt.Sprintf("unable to write %d log entries to the database: %v", len(batch), err))
		}
		if n := w.dropped.Swap(0); n > 0 {
			w.warn(fmt.Sprintf("log queue was full, %d entries were dropped", n))
		}
		batch = batch[:0]
	}

	for {
		select {
		case e, ok := <-w.ch:
			if !ok {
				flush()
				return
			}
			batch = append(batch, e)
			if len(batch) >= w.batchSize {
				flush()
			}
		case <-ticker.C:
			flush()
		}
	}
}

func (w *dbWriter) warn(msg string) {
	if time.Since(w.lastWarn) < warnEvery && !w.lastWarn.IsZero() {
		return
	}
	w.lastWarn = time.Now()
	fmt.Fprintln(os.Stderr, "logger: "+msg)
}

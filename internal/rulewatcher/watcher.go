package rulewatcher

import (
	"context"
	"sync"
	"time"

	"github.com/goflow/goflow/internal/rulesource"
)

type Watcher struct {
	source   rulesource.FileSource
	interval time.Duration
	mu       sync.Mutex
	lastErr  error
}

func New(source rulesource.FileSource, interval time.Duration) *Watcher {
	return &Watcher{source: source, interval: interval}
}

func (w *Watcher) Run(ctx context.Context, reload func([]byte) error) error {
	err := w.source.Watch(ctx, w.interval, func(content []byte) error {
		if reloadErr := reload(content); reloadErr != nil {
			w.mu.Lock()
			w.lastErr = reloadErr
			w.mu.Unlock()
			// Keep watching after a transient reload failure.
			return nil
		}
		w.mu.Lock()
		w.lastErr = nil
		w.mu.Unlock()
		return nil
	})
	return err
}

func (w *Watcher) LastError() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.lastErr
}

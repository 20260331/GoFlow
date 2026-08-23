package rulewatcher

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/goflow/goflow/internal/rulesource"
)

func TestBug026_WatcherRetriesUnchangedRuleAfterReloadFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "order.flow")
	if err := os.WriteFile(path, []byte("chain orderFlow { THEN(validate) }"), 0o600); err != nil {
		t.Fatal(err)
	}

	watcher := New(rulesource.FileSource{Path: path}, time.Millisecond)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	firstAttempt := make(chan struct{})
	var attempts atomic.Int32
	done := make(chan error, 1)
	go func() {
		done <- watcher.Run(ctx, func([]byte) error {
			if attempts.Add(1) == 1 {
				close(firstAttempt)
				return errors.New("temporary compile failure")
			}
			return nil
		})
	}()

	select {
	case <-firstAttempt:
	case <-time.After(time.Second):
		t.Fatal("watcher did not attempt the initial reload")
	}

	// The rule file is unchanged. A transient reload failure must remain eligible
	// for the next polling attempt instead of being acknowledged as applied.
	time.Sleep(25 * time.Millisecond)
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("watcher returned %v, want context cancellation", err)
	}
	if got := attempts.Load(); got < 2 {
		t.Fatalf("reload attempts = %d, want retry after transient failure", got)
	}
}

package executor

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/goflow/goflow/internal/core"
	"github.com/goflow/goflow/internal/plan"
	"github.com/goflow/goflow/internal/retry"
)

type bug022Node struct {
	mu       sync.Mutex
	started  int
	canceled chan struct{}
}

func (n *bug022Node) Name() string { return "retryable" }

func (n *bug022Node) Execute(ctx context.Context, _ *core.ExecutionContext) error {
	n.mu.Lock()
	n.started++
	attempt := n.started
	n.mu.Unlock()
	if attempt == 1 {
		close(n.canceled)
		return errors.New("temporary")
	}
	return ctx.Err()
}

func (n *bug022Node) Attempts() int {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.started
}

func TestBug022_CancelDuringRetryBackoffDoesNotStartAnotherAttempt(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	node := &bug022Node{canceled: make(chan struct{})}
	executor := New(Config{
		Retry: retry.Policy{MaxAttempts: 2, InitialDelay: 30 * time.Millisecond},
	})
	root := &plan.Node{Kind: plan.KindNode, Name: node.Name(), Impl: node}

	result := make(chan error, 1)
	go func() { result <- executor.Execute(ctx, root, core.NewExecutionContext(nil)) }()
	<-node.canceled
	cancel()

	select {
	case err := <-result:
		if !errors.Is(err, core.ErrExecutionCanceled) {
			t.Fatalf("error = %v, want execution cancellation", err)
		}
	case <-time.After(time.Second):
		t.Fatal("execution did not stop")
	}
	if attempts := node.Attempts(); attempts != 1 {
		t.Fatalf("attempts = %d, want 1", attempts)
	}
}

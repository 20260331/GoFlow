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

type retryGateNode struct {
	firstStarted chan<- struct{}
	release      <-chan struct{}
	attempts     int
	mu           sync.Mutex
}

func (n *retryGateNode) Name() string { return "retry" }

func (n *retryGateNode) Execute(_ context.Context, _ *core.ExecutionContext) error {
	n.mu.Lock()
	n.attempts++
	attempt := n.attempts
	n.mu.Unlock()
	if attempt == 1 {
		close(n.firstStarted)
		<-n.release
	}
	return errors.New("temporary failure")
}

type completionNode struct {
	ran  chan<- struct{}
	once sync.Once
}

func (n *completionNode) Name() string { return "fresh" }

func (n *completionNode) Execute(_ context.Context, _ *core.ExecutionContext) error {
	n.once.Do(func() { close(n.ran) })
	return nil
}

func TestBug031_CanceledRetryReleasesGlobalLimiter(t *testing.T) {
	firstStarted := make(chan struct{})
	releaseFirst := make(chan struct{})
	freshRan := make(chan struct{})

	exec := New(Config{
		MaxConcurrency: 1,
		Retry: retry.Policy{
			MaxAttempts:  2,
			InitialDelay: 250 * time.Millisecond,
		},
	})
	retrying := &plan.Node{Kind: plan.KindNode, Name: "retry", Impl: &retryGateNode{firstStarted: firstStarted, release: releaseFirst}}
	fresh := &plan.Node{Kind: plan.KindNode, Name: "fresh", Impl: &completionNode{ran: freshRan}}

	firstCtx, cancelFirst := context.WithCancel(context.Background())
	defer cancelFirst()
	firstDone := make(chan error, 1)
	go func() { firstDone <- exec.Execute(firstCtx, retrying, core.NewExecutionContext(nil)) }()

	select {
	case <-firstStarted:
	case <-time.After(time.Second):
		t.Fatal("retrying node did not start")
	}
	cancelFirst()
	close(releaseFirst)

	freshDone := make(chan error, 1)
	go func() { freshDone <- exec.Execute(context.Background(), fresh, core.NewExecutionContext(nil)) }()
	select {
	case <-freshRan:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("canceled retry kept the global limiter occupied during backoff")
	}

	select {
	case err := <-freshDone:
		if err != nil {
			t.Fatalf("fresh execution failed: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("fresh execution remained blocked after retry backoff")
	}
	select {
	case <-firstDone:
	case <-time.After(time.Second):
		t.Fatal("canceled retry did not finish")
	}
}

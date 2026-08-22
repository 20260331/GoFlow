package goflow_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/goflow/goflow/pkg/goflow"
)

type cancelDuringRetryNode struct {
	mu       sync.Mutex
	attempts int
	first    chan struct{}
}

func (n *cancelDuringRetryNode) Name() string { return "unstable" }

func (n *cancelDuringRetryNode) Execute(context.Context, *goflow.ExecutionContext) error {
	n.mu.Lock()
	n.attempts++
	attempt := n.attempts
	n.mu.Unlock()
	if attempt == 1 {
		close(n.first)
		return errors.New("temporary failure")
	}
	return nil
}

func TestTargetBehavior(t *testing.T) {
	node := &cancelDuringRetryNode{first: make(chan struct{})}
	registry := goflow.NewRegistry()
	if err := registry.Register("unstable", func() goflow.Node { return node }); err != nil {
		t.Fatal(err)
	}
	engine, err := goflow.New(goflow.Config{
		Registry:      registry,
		Rules:         []byte(`chain flow { unstable }`),
		RetryAttempts: 2,
		RetryDelay:    40 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct {
		result *goflow.ExecutionResult
		err    error
	}, 1)
	go func() {
		result, runErr := engine.Execute(ctx, "flow", nil)
		done <- struct {
			result *goflow.ExecutionResult
			err    error
		}{result: result, err: runErr}
	}()
	<-node.first
	cancel()
	out := <-done
	if !errors.Is(out.err, goflow.ErrExecutionCanceled) {
		t.Fatalf("error = %v, result = %#v, want execution canceled", out.err, out.result)
	}
	if out.result == nil || out.result.Status != goflow.ExecutionCanceled {
		t.Fatalf("result = %#v, want canceled execution", out.result)
	}
	node.mu.Lock()
	attempts := node.attempts
	node.mu.Unlock()
	if attempts != 1 {
		t.Fatalf("attempts = %d, want 1 after cancellation during retry wait", attempts)
	}
}

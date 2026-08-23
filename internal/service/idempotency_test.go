package service

import (
	"context"
	"sync"
	"testing"

	"github.com/goflow/goflow/pkg/goflow"
)

type blockingNode struct {
	started chan<- struct{}
	release <-chan struct{}
	once    *sync.Once
}

func (blockingNode) Name() string { return "block" }

func (n blockingNode) Execute(ctx context.Context, _ *goflow.ExecutionContext) error {
	n.once.Do(func() { close(n.started) })
	select {
	case <-n.release:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func TestStartReusesExistingExecutionIDForIdempotencyKey(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once

	registry := goflow.NewRegistry()
	if err := registry.Register("block", func() goflow.Node {
		return blockingNode{started: started, release: release, once: &once}
	}); err != nil {
		t.Fatal(err)
	}
	engine, err := goflow.New(goflow.Config{
		Registry:            registry,
		Rules:               []byte("chain flow { block }"),
		ExecutionRepository: goflow.NewMemoryExecutionRepository(),
	})
	if err != nil {
		t.Fatal(err)
	}
	service := NewExecutionService(engine)

	firstID, err := service.Start(context.Background(), "flow", nil, "request-42")
	if err != nil {
		t.Fatal(err)
	}
	<-started

	secondID, err := service.Start(context.Background(), "flow", nil, "request-42")
	if err != nil {
		t.Fatal(err)
	}
	if secondID != firstID {
		t.Fatalf("duplicate request id = %q, want %q", secondID, firstID)
	}

	close(release)
}

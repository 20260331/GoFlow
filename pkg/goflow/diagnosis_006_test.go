package goflow_test

import (
	"context"
	"errors"
	"testing"

	"github.com/goflow/goflow/pkg/goflow"
)

type diagnosis006FailureNode struct{}

func (diagnosis006FailureNode) Name() string { return "fail" }

func (diagnosis006FailureNode) Execute(context.Context, *goflow.ExecutionContext) error {
	return errors.New("downstream unavailable")
}

func TestBug006_IdempotentFailureReplayPreservesError(t *testing.T) {
	registry := goflow.NewRegistry()
	if err := registry.Register("fail", func() goflow.Node { return diagnosis006FailureNode{} }); err != nil {
		t.Fatal(err)
	}
	engine, err := goflow.New(goflow.Config{
		Registry:            registry,
		Rules:               []byte(`chain flow { fail }`),
		ExecutionRepository: goflow.NewMemoryExecutionRepository(),
	})
	if err != nil {
		t.Fatal(err)
	}

	first, firstErr := engine.ExecuteWithOptions(context.Background(), "flow", nil, goflow.ExecuteOptions{IdempotencyKey: "failure-replay"})
	if first == nil || !errors.Is(firstErr, goflow.ErrNodeFailed) {
		t.Fatalf("first execution = %#v, error = %v; want a failed execution", first, firstErr)
	}

	second, secondErr := engine.ExecuteWithOptions(context.Background(), "flow", nil, goflow.ExecuteOptions{IdempotencyKey: "failure-replay"})
	if second == nil {
		t.Fatal("idempotent replay returned a nil result")
	}
	if second.Status != goflow.ExecutionFailed {
		t.Fatalf("replayed status = %s, want %s", second.Status, goflow.ExecutionFailed)
	}
	if secondErr == nil {
		t.Fatal("idempotent replay returned nil error for the failed execution")
	}
}

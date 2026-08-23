package goflow_test

import (
	"context"
	"errors"
	"testing"

	"github.com/goflow/goflow/pkg/goflow"
)

type cancelingNode012 struct{}

func (cancelingNode012) Name() string { return "cancel" }

func (cancelingNode012) Execute(context.Context, *goflow.ExecutionContext) error {
	return context.Canceled
}

func TestTargetBehavior012_NodeCancellationKeepsErrorAndStatus(t *testing.T) {
	registry := goflow.NewRegistry()
	if err := registry.Register("cancel", func() goflow.Node { return cancelingNode012{} }); err != nil {
		t.Fatal(err)
	}
	engine, err := goflow.New(goflow.Config{
		Registry: registry,
		Rules:    []byte(`chain flow { cancel }`),
	})
	if err != nil {
		t.Fatal(err)
	}
	result, err := engine.Execute(context.Background(), "flow", nil)
	if !errors.Is(err, goflow.ErrExecutionCanceled) {
		t.Fatalf("error = %v, want ErrExecutionCanceled", err)
	}
	if result.Status != goflow.ExecutionCanceled {
		t.Fatalf("status = %s, want canceled", result.Status)
	}
}

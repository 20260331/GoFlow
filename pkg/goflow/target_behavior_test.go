package goflow_test

import (
	"context"
	"errors"
	"testing"

	"github.com/goflow/goflow/pkg/goflow"
)

var errPaymentDeclined = errors.New("payment declined")

type failingNode struct{}

func (failingNode) Name() string { return "charge" }

func (failingNode) Execute(context.Context, *goflow.ExecutionContext) error {
	return errPaymentDeclined
}

func TestTargetBehavior(t *testing.T) {
	registry := goflow.NewRegistry()
	if err := registry.Register("charge", func() goflow.Node { return failingNode{} }); err != nil {
		t.Fatal(err)
	}
	engine, err := goflow.New(goflow.Config{Registry: registry, Rules: []byte(`chain payment { charge }`)})
	if err != nil {
		t.Fatal(err)
	}

	result, err := engine.Execute(context.Background(), "payment", nil)
	if result == nil {
		t.Fatal("result is nil")
	}
	if !errors.Is(err, goflow.ErrNodeFailed) {
		t.Fatalf("error = %v, want ErrNodeFailed in error chain", err)
	}
	if !errors.Is(err, errPaymentDeclined) {
		t.Fatalf("error = %v, want original node error in error chain", err)
	}
	if result.Status != goflow.ExecutionFailed {
		t.Fatalf("status = %s, want %s", result.Status, goflow.ExecutionFailed)
	}
}

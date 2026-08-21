package goflow_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/goflow/goflow/pkg/goflow"
)

func TestTargetBehavior(t *testing.T) {
	registry := newRegistry(testNode{name: "slow", delay: 40 * time.Millisecond})
	engine, err := goflow.New(goflow.Config{
		Registry: registry,
		Rules:    []byte(`chain flow { slow }`),
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Millisecond)
	defer cancel()
	result, err := engine.Execute(ctx, "flow", nil)
	if !errors.Is(err, goflow.ErrExecutionTimeout) {
		t.Fatalf("error = %v, result = %#v, want execution timeout", err, result)
	}
	if result == nil || result.Status != goflow.ExecutionCanceled {
		t.Fatalf("result = %#v, want canceled execution", result)
	}
}

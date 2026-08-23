package goflow_test

import (
	"context"
	"testing"

	"github.com/goflow/goflow/pkg/goflow"
)

type bug025MutateArgumentsNode struct{}

func (bug025MutateArgumentsNode) Name() string { return "mutateArguments" }

func (bug025MutateArgumentsNode) Execute(context.Context, *goflow.ExecutionContext) error {
	return nil
}

func (bug025MutateArgumentsNode) ExecuteWithArgs(_ context.Context, _ *goflow.ExecutionContext, arguments map[string]any) error {
	arguments["mode"] = "changed-by-node"
	return nil
}

type bug025ReadArgumentsNode struct {
	seen *string
}

func (n bug025ReadArgumentsNode) Name() string { return "readArguments" }

func (n bug025ReadArgumentsNode) Execute(_ context.Context, execution *goflow.ExecutionContext) error {
	arguments, ok := execution.Arguments("mutateArguments")
	if !ok {
		return goflow.ErrRuleValidation
	}
	mode, _ := arguments["mode"].(string)
	*n.seen = mode
	return nil
}

func TestBug025_ParameterizedNodeArgumentsStayIsolated(t *testing.T) {
	seen := ""
	registry := goflow.NewRegistry()
	if err := registry.Register("mutateArguments", func() goflow.Node { return bug025MutateArgumentsNode{} }); err != nil {
		t.Fatal(err)
	}
	if err := registry.Register("readArguments", func() goflow.Node { return bug025ReadArgumentsNode{seen: &seen} }); err != nil {
		t.Fatal(err)
	}
	engine, err := goflow.New(goflow.Config{
		Registry: registry,
		Rules:    []byte(`chain flow { THEN(mutateArguments(mode = "original"), readArguments) }`),
	})
	if err != nil {
		t.Fatal(err)
	}

	result, err := engine.Execute(context.Background(), "flow", nil)
	if err != nil {
		t.Fatal(err)
	}
	if seen != "original" {
		t.Fatalf("arguments seen by later node = %q, want %q", seen, "original")
	}

	arguments, ok := result.Context.Arguments("mutateArguments")
	if !ok {
		t.Fatal("missing saved arguments")
	}
	arguments["mode"] = "changed-by-caller"
	arguments, ok = result.Context.Arguments("mutateArguments")
	if !ok || arguments["mode"] != "original" {
		t.Fatalf("saved arguments = %#v, want mode %q", arguments, "original")
	}
}

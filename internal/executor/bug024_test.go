package executor

import (
	"context"
	"reflect"
	"testing"

	"github.com/goflow/goflow/internal/ast"
	"github.com/goflow/goflow/internal/core"
	"github.com/goflow/goflow/internal/plan"
)

type mutatingArgumentsNode struct{}

func (mutatingArgumentsNode) Name() string { return "mutate" }

func (mutatingArgumentsNode) Execute(context.Context, *core.ExecutionContext) error { return nil }

func (mutatingArgumentsNode) ExecuteWithArgs(_ context.Context, _ *core.ExecutionContext, args map[string]any) error {
	options, ok := args["options"].(map[string]any)
	if !ok {
		return &argumentTypeError{}
	}
	options["mode"] = "changed by node"
	args["node_only"] = true
	return nil
}

type argumentTypeError struct{}

func (*argumentTypeError) Error() string { return "options argument has unexpected type" }

func TestBug024_ParameterizedArgumentsAreIsolated(t *testing.T) {
	input := map[string]any{"options": map[string]any{"mode": "caller"}}
	exec := core.NewExecutionContext(input)
	root := &plan.Node{
		Kind: plan.KindNode,
		Name: "mutate",
		Impl: mutatingArgumentsNode{},
		Args: map[string]ast.Expr{
			"options": ast.Variable{Path: "input.options"},
		},
	}

	if err := New(Config{}).Execute(context.Background(), root, exec); err != nil {
		t.Fatal(err)
	}

	want := map[string]any{"mode": "caller"}
	if !reflect.DeepEqual(input["options"], want) {
		t.Fatalf("input options were mutated: %#v", input["options"])
	}
	stored, ok := exec.Arguments("mutate")
	if !ok {
		t.Fatal("stored arguments are missing")
	}
	if !reflect.DeepEqual(stored["options"], want) {
		t.Fatalf("stored options were mutated: %#v", stored["options"])
	}
	if _, ok := stored["node_only"]; ok {
		t.Fatalf("node-only argument leaked into stored snapshot: %#v", stored)
	}
}

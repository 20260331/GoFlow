package goflow_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/goflow/goflow/pkg/goflow"
)

type loopNode struct {
	name   string
	output any
	seen   *[]string
}

func (n loopNode) Name() string { return n.name }
func (n loopNode) Execute(_ context.Context, exec *goflow.ExecutionContext) error {
	if n.seen != nil {
		value, _ := exec.Get("item")
		*n.seen = append(*n.seen, value.(string))
	}
	if n.output != nil {
		exec.SetOutput(n.name, n.output)
	}
	return nil
}

func TestTargetBehavior(t *testing.T) {
	seen := make([]string, 0, 4)
	registry := goflow.NewRegistry()
	for _, node := range []loopNode{
		{name: "outerItems", output: []string{"a", "b"}},
		{name: "innerItems", output: []string{"x"}},
		{name: "innerCapture", seen: &seen},
		{name: "outerCapture", seen: &seen},
	} {
		node := node
		if err := registry.Register(node.name, func() goflow.Node { return node }); err != nil {
			t.Fatal(err)
		}
	}
	engine, err := goflow.New(goflow.Config{Registry: registry, Rules: []byte(`
chain flow { FOR(outerItems, THEN(FOR(innerItems, innerCapture), outerCapture)) }
`)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := engine.Execute(context.Background(), "flow", nil); err != nil {
		t.Fatal(err)
	}
	if want := []string{"x", "a", "x", "b"}; !reflect.DeepEqual(seen, want) {
		t.Fatalf("nested loop items = %#v, want %#v", seen, want)
	}
}

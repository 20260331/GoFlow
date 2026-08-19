package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/goflow/goflow/internal/cli"
	"github.com/goflow/goflow/pkg/goflow"
)

type printNode struct{ name string }

func (n printNode) Name() string { return n.name }

func (n printNode) Execute(_ context.Context, exec *goflow.ExecutionContext) error {
	fmt.Printf("node=%s input=%v\n", n.name, exec.Input())
	exec.SetOutput(n.name, n.name)
	return nil
}

type boolNode struct {
	name  string
	value bool
}

func (n boolNode) Name() string { return n.name }

func (n boolNode) Execute(_ context.Context, exec *goflow.ExecutionContext) error {
	exec.SetOutput(n.name, n.value)
	return nil
}

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "validate" || os.Args[1] == "run") {
		if err := cli.Execute(os.Args[1], os.Args[2:]); err != nil {
			fatal(err)
		}
		return
	}
	rulePath := flag.String("rule", "", "path to a GoFlow rule file")
	chain := flag.String("chain", "", "chain to execute")
	input := flag.String("input", "", "input string")
	flag.Parse()
	if *rulePath == "" || *chain == "" {
		flag.Usage()
		os.Exit(2)
	}
	rules, err := os.ReadFile(*rulePath)
	if err != nil {
		fatal(err)
	}
	registry := goflow.NewRegistry()
	for _, name := range []string{"print", "validate", "finish", "notify", "fallback"} {
		name := name
		if err := registry.Register(name, func() goflow.Node { return printNode{name: name} }); err != nil {
			fatal(err)
		}
	}
	if err := registry.Register("is_valid", func() goflow.Node { return boolNode{name: "is_valid", value: true} }); err != nil {
		fatal(err)
	}
	engine, err := goflow.New(goflow.Config{Registry: registry, Rules: rules})
	if err != nil {
		fatal(err)
	}
	result, err := engine.Execute(context.Background(), *chain, *input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "execution failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("status=%s trace_entries=%d\n", result.Status, len(result.Trace))
}

func fatal(err error) {
	if strings.TrimSpace(err.Error()) != "" {
		fmt.Fprintln(os.Stderr, err)
	}
	os.Exit(1)
}

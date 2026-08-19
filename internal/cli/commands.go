package cli

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/goflow/goflow/pkg/goflow"
)

func Execute(command string, args []string) error {
	switch command {
	case "validate":
		return validate(args)
	case "run":
		return run(args)
	default:
		return fmt.Errorf("unknown command %q", command)
	}
}

func validate(args []string) error {
	flags := flag.NewFlagSet("validate", flag.ContinueOnError)
	path := flags.String("file", "", "rule file")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *path == "" {
		return fmt.Errorf("--file is required")
	}
	rules, err := os.ReadFile(*path)
	if err != nil {
		return err
	}
	registry := demoRegistry()
	engine, err := goflow.New(goflow.Config{Registry: registry})
	if err != nil {
		return err
	}
	return engine.Validate(context.Background(), rules)
}

func run(args []string) error {
	flags := flag.NewFlagSet("run", flag.ContinueOnError)
	path := flags.String("file", "", "rule file")
	chain := flags.String("chain", "", "chain name")
	input := flags.String("input", "", "input value")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *path == "" || *chain == "" {
		return fmt.Errorf("--file and --chain are required")
	}
	rules, err := os.ReadFile(*path)
	if err != nil {
		return err
	}
	engine, err := goflow.New(goflow.Config{Registry: demoRegistry(), Rules: rules})
	if err != nil {
		return err
	}
	result, err := engine.Execute(context.Background(), *chain, *input)
	if err != nil {
		return err
	}
	fmt.Printf("execution_id=%s status=%s\n", result.ExecutionID, result.Status)
	return nil
}

type demoNode struct {
	name   string
	output any
}

func (n demoNode) Name() string { return n.name }
func (n demoNode) Execute(_ context.Context, exec *goflow.ExecutionContext) error {
	if n.output != nil {
		exec.SetOutput(n.name, n.output)
	}
	return nil
}

func demoRegistry() *goflow.Registry {
	registry := goflow.NewRegistry()
	for _, name := range []string{"print", "validate", "finish", "notify", "fallback"} {
		name := name
		_ = registry.Register(name, func() goflow.Node { return demoNode{name: name} })
	}
	_ = registry.Register("is_valid", func() goflow.Node { return demoNode{name: "is_valid", output: true} })
	return registry
}

package compiler

import (
	"fmt"
	"strings"

	"github.com/goflow/goflow/internal/ast"
	"github.com/goflow/goflow/internal/core"
	"github.com/goflow/goflow/internal/plan"
)

type Compiler struct{ registry *core.Registry }

func New(registry *core.Registry) *Compiler { return &Compiler{registry: registry} }

func (c *Compiler) Compile(doc ast.Document) (*plan.Plan, error) {
	result := plan.New()
	for _, chain := range doc.Chains {
		if chain.Name == "" {
			return nil, fmt.Errorf("%w: empty chain name", core.ErrRuleValidation)
		}
		if _, exists := result.Chains[chain.Name]; exists {
			return nil, fmt.Errorf("%w: duplicate chain %q", core.ErrRuleValidation, chain.Name)
		}
		root, err := c.compileExpr(chain.Body)
		if err != nil {
			return nil, fmt.Errorf("chain %q: %w", chain.Name, err)
		}
		result.Chains[chain.Name] = plan.Chain{Name: chain.Name, Root: root}
	}
	if len(result.Chains) == 0 {
		return nil, fmt.Errorf("%w: no chains found", core.ErrRuleValidation)
	}
	return result, nil
}

func (c *Compiler) compileExpr(expr ast.Expr) (*plan.Node, error) {
	switch value := expr.(type) {
	case ast.NodeRef:
		node, err := c.registry.Resolve(value.Name)
		if err != nil {
			return nil, err
		}
		return &plan.Node{Kind: plan.KindNode, Name: node.Name(), Impl: node, Args: value.Args}, nil
	case ast.Call:
		return c.compileCall(value)
	default:
		return nil, fmt.Errorf("%w: %s cannot be executed as a node", core.ErrRuleValidation, ast.TypeName(expr))
	}
}

func (c *Compiler) compileCall(call ast.Call) (*plan.Node, error) {
	op := strings.ToUpper(call.Operator)
	result := &plan.Node{Name: op}
	switch op {
	case "IF":
		if len(call.Args) < 2 || len(call.Args) > 3 {
			return nil, fmt.Errorf("%w: IF needs two or three arguments", core.ErrRuleValidation)
		}
		result.Kind = plan.KindIf
		condition, value, err := c.compileSelector(call.Args[0])
		if err != nil {
			return nil, err
		}
		result.Value = value
		if condition != nil {
			result.Children = append(result.Children, condition)
		}
		for _, arg := range call.Args[1:] {
			child, err := c.compileExpr(arg)
			if err != nil {
				return nil, err
			}
			result.Children = append(result.Children, child)
		}
		return result, nil
	case "THEN", "WHEN":
		if len(call.Args) == 0 {
			return nil, fmt.Errorf("%w: %s needs at least one argument", core.ErrRuleValidation, op)
		}
		if op == "THEN" {
			result.Kind = plan.KindThen
		} else {
			result.Kind = plan.KindWhen
		}
		for _, arg := range call.Args {
			child, err := c.compileExpr(arg)
			if err != nil {
				return nil, err
			}
			result.Children = append(result.Children, child)
		}
		return result, nil
	case "SWITCH":
		if len(call.Args) != 2 {
			return nil, fmt.Errorf("%w: SWITCH needs selector and map", core.ErrRuleValidation)
		}
		selector, value, err := c.compileSelector(call.Args[0])
		if err != nil {
			return nil, err
		}
		mapping, ok := call.Args[1].(ast.MapExpr)
		if !ok || len(mapping.Entries) == 0 {
			return nil, fmt.Errorf("%w: SWITCH needs a non-empty map", core.ErrRuleValidation)
		}
		result.Kind = plan.KindSwitch
		result.Value = value
		if selector != nil {
			result.Children = []*plan.Node{selector}
		}
		result.Cases = make(map[string]*plan.Node)
		for _, entry := range mapping.Entries {
			if entry.Key == "default" {
				if result.Default != nil {
					return nil, fmt.Errorf("%w: duplicate SWITCH default", core.ErrRuleValidation)
				}
				result.Default, err = c.compileExpr(entry.Value)
			} else {
				if _, exists := result.Cases[entry.Key]; exists {
					return nil, fmt.Errorf("%w: duplicate SWITCH case %q", core.ErrRuleValidation, entry.Key)
				}
				result.Cases[entry.Key], err = c.compileExpr(entry.Value)
			}
			if err != nil {
				return nil, err
			}
		}
		return result, nil
	case "FOR":
		if len(call.Args) != 2 {
			return nil, fmt.Errorf("%w: FOR needs items and body", core.ErrRuleValidation)
		}
		items, value, err := c.compileSelector(call.Args[0])
		if err != nil {
			return nil, err
		}
		body, err := c.compileExpr(call.Args[1])
		if err != nil {
			return nil, err
		}
		result.Kind = plan.KindFor
		result.Value = value
		if items != nil {
			result.Children = append(result.Children, items)
		}
		result.Children = append(result.Children, body)
		return result, nil
	default:
		if !c.registry.Has(call.Operator) {
			return nil, fmt.Errorf("%w: unknown operator or node %q", core.ErrRuleValidation, call.Operator)
		}
		node, err := c.registry.Resolve(call.Operator)
		if err != nil {
			return nil, err
		}
		args := make(map[string]ast.Expr, len(call.Named)+len(call.Args))
		for name, value := range call.Named {
			args[name] = value
		}
		for index, value := range call.Args {
			args[fmt.Sprintf("arg%d", index)] = value
		}
		return &plan.Node{Kind: plan.KindNode, Name: call.Operator, Impl: node, Args: args}, nil
	}
}

func (c *Compiler) compileSelector(expr ast.Expr) (*plan.Node, ast.Expr, error) {
	switch value := expr.(type) {
	case ast.NodeRef:
		node, err := c.compileExpr(value)
		return node, nil, err
	case ast.Call:
		if c.registry.Has(value.Operator) {
			node, err := c.compileExpr(value)
			return node, nil, err
		}
	}
	return nil, expr, nil
}

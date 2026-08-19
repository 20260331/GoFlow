package plan

import (
	"github.com/goflow/goflow/internal/ast"
	"github.com/goflow/goflow/internal/core"
)

type Kind int

const (
	KindNode Kind = iota
	KindThen
	KindWhen
	KindIf
	KindSwitch
	KindFor
)

type Node struct {
	Kind     Kind
	Name     string
	Children []*Node
	Cases    map[string]*Node
	Default  *Node
	Impl     core.Node
	Args     map[string]ast.Expr
	Value    ast.Expr
}

type Chain struct {
	Name string
	Root *Node
}

type Plan struct {
	Chains map[string]Chain
}

func New() *Plan { return &Plan{Chains: make(map[string]Chain)} }

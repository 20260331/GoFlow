package ast

import "fmt"

type Expr interface{ expr() }

type NodeRef struct {
	Name string
	Args map[string]Expr
}

func (NodeRef) expr() {}

type Literal struct{ Value any }

func (Literal) expr() {}

type Variable struct{ Path string }

func (Variable) expr() {}

type Unary struct {
	Operator string
	Expr     Expr
}

func (Unary) expr() {}

type Binary struct {
	Operator    string
	Left, Right Expr
}

func (Binary) expr() {}

type Call struct {
	Operator string
	Args     []Expr
	Named    map[string]Expr
}

func (Call) expr() {}

type MapEntry struct {
	Key   string
	Value Expr
}

type MapExpr struct{ Entries []MapEntry }

func (MapExpr) expr() {}

type Chain struct {
	Name   string
	Params []string
	Body   Expr
}

type Document struct{ Chains []Chain }

func (d Document) Chain(name string) (Chain, bool) {
	for _, chain := range d.Chains {
		if chain.Name == name {
			return chain, true
		}
	}
	return Chain{}, false
}

func TypeName(expr Expr) string {
	switch expr.(type) {
	case NodeRef:
		return "node"
	case Literal:
		return "literal"
	case Variable:
		return "variable"
	case Unary, Binary:
		return "expression"
	case Call:
		return "operator"
	case MapExpr:
		return "map"
	default:
		return fmt.Sprintf("%T", expr)
	}
}

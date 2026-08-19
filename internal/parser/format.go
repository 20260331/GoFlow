package parser

import (
	"fmt"
	"strings"

	"github.com/goflow/goflow/internal/ast"
)

func Format(document ast.Document) string {
	var builder strings.Builder
	for _, chain := range document.Chains {
		builder.WriteString("chain ")
		builder.WriteString(chain.Name)
		if len(chain.Params) > 0 {
			builder.WriteString("(")
			builder.WriteString(strings.Join(chain.Params, ", "))
			builder.WriteString(")")
		}
		builder.WriteString(" {\n    ")
		builder.WriteString(formatExpr(chain.Body))
		builder.WriteString("\n}\n")
	}
	return builder.String()
}

func formatExpr(expr ast.Expr) string {
	switch value := expr.(type) {
	case ast.NodeRef:
		if len(value.Args) == 0 {
			return value.Name
		}
		return value.Name + "(...)"
	case ast.Literal:
		return fmt.Sprint(value.Value)
	case ast.Variable:
		return "$" + value.Path
	case ast.Unary:
		return value.Operator + formatExpr(value.Expr)
	case ast.Binary:
		return formatExpr(value.Left) + " " + value.Operator + " " + formatExpr(value.Right)
	case ast.Call:
		args := make([]string, 0, len(value.Args))
		for _, arg := range value.Args {
			args = append(args, formatExpr(arg))
		}
		return value.Operator + "(" + strings.Join(args, ", ") + ")"
	case ast.MapExpr:
		entries := make([]string, 0, len(value.Entries))
		for _, entry := range value.Entries {
			entries = append(entries, entry.Key+": "+formatExpr(entry.Value))
		}
		return "{" + strings.Join(entries, ", ") + "}"
	default:
		return "<unknown>"
	}
}

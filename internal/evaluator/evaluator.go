package evaluator

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/goflow/goflow/internal/ast"
	"github.com/goflow/goflow/internal/core"
)

func Evaluate(expr ast.Expr, exec *core.ExecutionContext) (any, error) {
	switch value := expr.(type) {
	case ast.Literal:
		return value.Value, nil
	case ast.Variable:
		return resolvePath(value.Path, exec)
	case ast.NodeRef:
		if result, ok := exec.Result(value.Name); ok {
			return result.Output, nil
		}
		if result, ok := exec.Get(value.Name); ok {
			return result, nil
		}
		return nil, fmt.Errorf("%w: variable %s is not defined", core.ErrRuleValidation, value.Name)
	case ast.Unary:
		operand, err := Evaluate(value.Expr, exec)
		if err != nil {
			return nil, err
		}
		switch value.Operator {
		case "!", "NOT":
			boolean, ok := operand.(bool)
			if !ok {
				return nil, typeError(value.Operator, operand, "bool")
			}
			return !boolean, nil
		case "-":
			number, ok := toFloat(operand)
			if !ok {
				return nil, typeError(value.Operator, operand, "number")
			}
			return -number, nil
		default:
			return nil, fmt.Errorf("%w: unknown unary operator %q", core.ErrRuleValidation, value.Operator)
		}
	case ast.Binary:
		return evaluateBinary(value, exec)
	case ast.MapExpr:
		result := make(map[string]any, len(value.Entries))
		for _, entry := range value.Entries {
			item, err := Evaluate(entry.Value, exec)
			if err != nil {
				return nil, err
			}
			result[entry.Key] = item
		}
		return result, nil
	case ast.Call:
		return nil, fmt.Errorf("%w: operator %s has no value result", core.ErrRuleValidation, value.Operator)
	default:
		return nil, fmt.Errorf("%w: unsupported expression %T", core.ErrRuleValidation, expr)
	}
}

func resolvePath(path string, exec *core.ExecutionContext) (any, error) {
	path = strings.TrimPrefix(path, "$")
	parts := strings.Split(path, ".")
	if len(parts) == 0 || parts[0] == "" {
		return nil, fmt.Errorf("%w: empty variable", core.ErrRuleValidation)
	}
	var current any
	switch parts[0] {
	case "input":
		current = exec.Input()
	case "context":
		if len(parts) == 1 {
			return nil, fmt.Errorf("%w: context requires a key", core.ErrRuleValidation)
		}
		value, ok := exec.Get(parts[1])
		if !ok {
			return nil, fmt.Errorf("%w: context.%s is not defined", core.ErrRuleValidation, parts[1])
		}
		current = value
		parts = parts[1:]
	case "result":
		if len(parts) < 2 {
			return nil, fmt.Errorf("%w: result requires a node name", core.ErrRuleValidation)
		}
		result, ok := exec.Result(parts[1])
		if !ok {
			return nil, fmt.Errorf("%w: result.%s is not defined", core.ErrRuleValidation, parts[1])
		}
		current = result.Output
		parts = parts[1:]
	default:
		value, ok := exec.Get(parts[0])
		if !ok {
			return nil, fmt.Errorf("%w: variable %s is not defined", core.ErrRuleValidation, path)
		}
		current = value
	}
	for _, part := range parts[1:] {
		var ok bool
		current, ok = field(current, part)
		if !ok {
			return nil, fmt.Errorf("%w: path %s is not defined", core.ErrRuleValidation, path)
		}
	}
	return current, nil
}

func field(value any, name string) (any, bool) {
	if value == nil {
		return nil, false
	}
	if mapping, ok := value.(map[string]any); ok {
		result, exists := mapping[name]
		return result, exists
	}
	rv := reflect.ValueOf(value)
	if rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return nil, false
		}
		rv = rv.Elem()
	}
	if rv.Kind() == reflect.Struct {
		field := rv.FieldByNameFunc(func(candidate string) bool { return strings.EqualFold(candidate, name) })
		if field.IsValid() && field.CanInterface() {
			return field.Interface(), true
		}
	}
	return nil, false
}

func evaluateBinary(expr ast.Binary, exec *core.ExecutionContext) (any, error) {
	left, err := Evaluate(expr.Left, exec)
	if err != nil {
		return nil, err
	}
	if expr.Operator == "AND" || expr.Operator == "OR" {
		leftBool, ok := left.(bool)
		if !ok {
			return nil, typeError(expr.Operator, left, "bool")
		}
		if expr.Operator == "AND" && !leftBool {
			return false, nil
		}
		if expr.Operator == "OR" && leftBool {
			return true, nil
		}
		right, err := Evaluate(expr.Right, exec)
		if err != nil {
			return nil, err
		}
		rightBool, ok := right.(bool)
		if !ok {
			return nil, typeError(expr.Operator, right, "bool")
		}
		if expr.Operator == "AND" {
			return leftBool && rightBool, nil
		}
		return leftBool || rightBool, nil
	}
	right, err := Evaluate(expr.Right, exec)
	if err != nil {
		return nil, err
	}
	if expr.Operator == "==" || expr.Operator == "!=" {
		equal := reflect.DeepEqual(left, right)
		if expr.Operator == "!=" {
			return !equal, nil
		}
		return equal, nil
	}
	if leftNumber, leftOK := toFloat(left); leftOK {
		if rightNumber, rightOK := toFloat(right); rightOK {
			switch expr.Operator {
			case ">":
				return leftNumber > rightNumber, nil
			case ">=":
				return leftNumber >= rightNumber, nil
			case "<":
				return leftNumber < rightNumber, nil
			case "<=":
				return leftNumber <= rightNumber, nil
			case "+":
				return leftNumber + rightNumber, nil
			case "-":
				return leftNumber - rightNumber, nil
			case "*":
				return leftNumber * rightNumber, nil
			case "/":
				if rightNumber == 0 {
					return nil, fmt.Errorf("%w: division by zero", core.ErrRuleValidation)
				}
				return leftNumber / rightNumber, nil
			}
		}
	}
	if expr.Operator == "+" {
		leftString, leftOK := left.(string)
		rightString, rightOK := right.(string)
		if leftOK && rightOK {
			return leftString + rightString, nil
		}
	}
	return nil, fmt.Errorf("%w: cannot apply %s to %T and %T", core.ErrRuleValidation, expr.Operator, left, right)
}

func toFloat(value any) (float64, bool) {
	switch number := value.(type) {
	case int:
		return float64(number), true
	case int8:
		return float64(number), true
	case int16:
		return float64(number), true
	case int32:
		return float64(number), true
	case int64:
		return float64(number), true
	case uint:
		return float64(number), true
	case uint8:
		return float64(number), true
	case uint16:
		return float64(number), true
	case uint32:
		return float64(number), true
	case uint64:
		return float64(number), true
	case float32:
		return float64(number), true
	case float64:
		return number, true
	case string:
		parsed, err := strconv.ParseFloat(number, 64)
		return parsed, err == nil
	default:
		return 0, false
	}
}

func typeError(operator string, value any, want string) error {
	return fmt.Errorf("%w: operator %s expects %s, got %T", core.ErrRuleValidation, operator, want, value)
}

package expression

import (
	"fmt"
	"strings"
	"time"
)

type Function func([]any) (any, error)

type Registry struct{ functions map[string]Function }

func NewRegistry() *Registry {
	r := &Registry{functions: make(map[string]Function)}
	r.Register("lower", func(args []any) (any, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("lower expects one argument")
		}
		return strings.ToLower(fmt.Sprint(args[0])), nil
	})
	r.Register("upper", func(args []any) (any, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("upper expects one argument")
		}
		return strings.ToUpper(fmt.Sprint(args[0])), nil
	})
	r.Register("now", func(args []any) (any, error) {
		if len(args) != 0 {
			return nil, fmt.Errorf("now expects no arguments")
		}
		return time.Now().UTC(), nil
	})
	return r
}

func (r *Registry) Register(name string, function Function) error {
	if name == "" || function == nil {
		return fmt.Errorf("invalid expression function")
	}
	if _, ok := r.functions[name]; ok {
		return fmt.Errorf("expression function %s already exists", name)
	}
	r.functions[name] = function
	return nil
}
func (r *Registry) Call(name string, args []any) (any, error) {
	function, ok := r.functions[name]
	if !ok {
		return nil, fmt.Errorf("expression function %s not found", name)
	}
	return function(args)
}

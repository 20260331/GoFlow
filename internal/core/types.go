package core

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"time"
)

// Node is a business component that can be called by a workflow plan.
type Node interface {
	Name() string
	Execute(context.Context, *ExecutionContext) error
}

// ParameterizedNode is optional. Nodes that implement it receive evaluated
// named arguments from the rule; ordinary Nodes remain fully compatible.
type ParameterizedNode interface {
	ExecuteWithArgs(context.Context, *ExecutionContext, map[string]any) error
}

type NodeFactory func() Node

type Registry struct {
	mu        sync.RWMutex
	factories map[string]NodeFactory
}

func NewRegistry() *Registry {
	return &Registry{factories: make(map[string]NodeFactory)}
}

func (r *Registry) Register(name string, factory NodeFactory) error {
	if name == "" {
		return fmt.Errorf("register node: %w", ErrInvalidNodeName)
	}
	if factory == nil {
		return fmt.Errorf("register node %q: %w", name, ErrNilNodeFactory)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.factories[name]; exists {
		return fmt.Errorf("register node %q: %w", name, ErrDuplicateNode)
	}
	r.factories[name] = factory
	return nil
}

func (r *Registry) Resolve(name string) (Node, error) {
	r.mu.RLock()
	factory, ok := r.factories[name]
	r.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("resolve node %q: %w", name, ErrNodeNotFound)
	}
	node := factory()
	if node == nil {
		return nil, fmt.Errorf("resolve node %q: %w", name, ErrNilNode)
	}
	return node, nil
}

func (r *Registry) Has(name string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, ok := r.factories[name]
	return ok
}

func (r *Registry) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	names := make([]string, 0, len(r.factories))
	for name := range r.factories {
		names = append(names, name)
	}
	return names
}

type ExecutionContext struct {
	input any

	valuesMu sync.RWMutex
	values   map[string]any

	resultsMu sync.RWMutex
	results   map[string]NodeResult
	argsMu    sync.RWMutex
	arguments map[string]map[string]any

	traceMu sync.Mutex
	trace   []TraceEntry
}

func NewExecutionContext(input any) *ExecutionContext {
	return &ExecutionContext{
		input:     input,
		values:    make(map[string]any),
		results:   make(map[string]NodeResult),
		arguments: make(map[string]map[string]any),
	}
}

func (e *ExecutionContext) Input() any { return e.input }

func (e *ExecutionContext) Set(key string, value any) {
	e.valuesMu.Lock()
	e.values[key] = value
	e.valuesMu.Unlock()
}

func (e *ExecutionContext) Get(key string) (any, bool) {
	e.valuesMu.RLock()
	value, ok := e.values[key]
	e.valuesMu.RUnlock()
	return value, ok
}

func (e *ExecutionContext) SetArguments(name string, arguments map[string]any) {
	e.argsMu.Lock()
	e.arguments[name] = cloneMap(arguments)
	e.argsMu.Unlock()
}

func (e *ExecutionContext) Arguments(name string) (map[string]any, bool) {
	e.argsMu.RLock()
	arguments, ok := e.arguments[name]
	e.argsMu.RUnlock()
	if !ok {
		return nil, false
	}
	return cloneMap(arguments), true
}

func (e *ExecutionContext) SetResult(name string, result NodeResult) {
	e.resultsMu.Lock()
	e.results[name] = result
	e.resultsMu.Unlock()
}

func (e *ExecutionContext) SetOutput(name string, output any) {
	e.resultsMu.Lock()
	result := e.results[name]
	result.Name = name
	result.Output = output
	e.results[name] = result
	e.resultsMu.Unlock()
}

func (e *ExecutionContext) Result(name string) (NodeResult, bool) {
	e.resultsMu.RLock()
	result, ok := e.results[name]
	e.resultsMu.RUnlock()
	return result, ok
}

func (e *ExecutionContext) AddTrace(entry TraceEntry) {
	e.traceMu.Lock()
	e.trace = append(e.trace, entry)
	e.traceMu.Unlock()
}

func (e *ExecutionContext) Trace() []TraceEntry {
	e.traceMu.Lock()
	defer e.traceMu.Unlock()
	result := make([]TraceEntry, len(e.trace))
	copy(result, e.trace)
	return result
}

func cloneMap(input map[string]any) map[string]any {
	result := make(map[string]any, len(input))
	for key, value := range input {
		result[key] = cloneValue(value)
	}
	return result
}

func cloneValue(value any) any {
	if value == nil {
		return nil
	}
	return cloneReflect(reflect.ValueOf(value)).Interface()
}

func cloneReflect(value reflect.Value) reflect.Value {
	if !value.IsValid() {
		return value
	}
	switch value.Kind() {
	case reflect.Interface:
		if value.IsNil() {
			return reflect.Zero(value.Type())
		}
		cloned := cloneReflect(value.Elem())
		result := reflect.New(value.Type()).Elem()
		result.Set(cloned)
		return result
	case reflect.Map:
		if value.IsNil() {
			return reflect.Zero(value.Type())
		}
		result := reflect.MakeMapWithSize(value.Type(), value.Len())
		iter := value.MapRange()
		for iter.Next() {
			result.SetMapIndex(iter.Key(), cloneReflect(iter.Value()))
		}
		return result
	case reflect.Slice:
		if value.IsNil() {
			return reflect.Zero(value.Type())
		}
		result := reflect.MakeSlice(value.Type(), value.Len(), value.Len())
		for index := 0; index < value.Len(); index++ {
			result.Index(index).Set(cloneReflect(value.Index(index)))
		}
		return result
	case reflect.Array:
		result := reflect.New(value.Type()).Elem()
		for index := 0; index < value.Len(); index++ {
			result.Index(index).Set(cloneReflect(value.Index(index)))
		}
		return result
	case reflect.Pointer:
		if value.IsNil() {
			return reflect.Zero(value.Type())
		}
		result := reflect.New(value.Elem().Type())
		result.Elem().Set(cloneReflect(value.Elem()))
		return result
	default:
		return value
	}
}

type NodeStatus string

const (
	NodeSucceeded NodeStatus = "succeeded"
	NodeFailed    NodeStatus = "failed"
	NodeSkipped   NodeStatus = "skipped"
	NodeCanceled  NodeStatus = "canceled"
)

type NodeResult struct {
	Name     string
	Status   NodeStatus
	Output   any
	Error    error
	Attempts int
	Duration time.Duration
}

type TraceEntry struct {
	Node      string
	Status    NodeStatus
	StartedAt time.Time
	EndedAt   time.Time
	Duration  time.Duration
	Attempts  int
	Error     error
}

type ExecutionStatus string

const (
	ExecutionSucceeded ExecutionStatus = "succeeded"
	ExecutionFailed    ExecutionStatus = "failed"
	ExecutionCanceled  ExecutionStatus = "canceled"
)

type ExecutionResult struct {
	ExecutionID string
	Chain       string
	Status      ExecutionStatus
	Output      any
	Error       error
	Trace       []TraceEntry
	Context     *ExecutionContext
}

var (
	ErrInvalidNodeName   = errors.New("invalid node name")
	ErrNilNodeFactory    = errors.New("nil node factory")
	ErrDuplicateNode     = errors.New("duplicate node")
	ErrNodeNotFound      = errors.New("node not found")
	ErrNilNode           = errors.New("node factory returned nil")
	ErrChainNotFound     = errors.New("chain not found")
	ErrRuleSyntax        = errors.New("rule syntax error")
	ErrRuleValidation    = errors.New("rule validation error")
	ErrExecutionTimeout  = errors.New("execution timeout")
	ErrExecutionCanceled = errors.New("execution canceled")
	ErrNodeFailed        = errors.New("node failed")
	ErrRouteNotFound     = errors.New("route not found")
	ErrLoopLimit         = errors.New("loop limit exceeded")
	ErrCircuitOpen       = errors.New("circuit breaker is open")
	ErrEngineClosed      = errors.New("engine is closed")
)

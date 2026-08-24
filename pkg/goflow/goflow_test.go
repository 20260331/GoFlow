package goflow_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/goflow/goflow/pkg/goflow"
)

type testNode struct {
	name    string
	output  any
	delay   time.Duration
	orderMu *sync.Mutex
	order   *[]string
}

func (n testNode) Name() string { return n.name }

func (n testNode) Execute(ctx context.Context, exec *goflow.ExecutionContext) error {
	if n.delay > 0 {
		timer := time.NewTimer(n.delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
	if n.order != nil {
		n.orderMu.Lock()
		*n.order = append(*n.order, n.name)
		n.orderMu.Unlock()
	}
	if n.name == "collect" {
		value, _ := exec.Get("item")
		items, _ := exec.Get("collected")
		collected, _ := items.([]any)
		collected = append(collected, value)
		exec.Set("collected", collected)
	}
	if n.output != nil {
		exec.SetOutput(n.name, n.output)
	}
	return nil
}

func newRegistry(nodes ...testNode) *goflow.Registry {
	registry := goflow.NewRegistry()
	for _, item := range nodes {
		item := item
		if err := registry.Register(item.name, func() goflow.Node { return item }); err != nil {
			panic(err)
		}
	}
	return registry
}

func TestEngineOperators(t *testing.T) {
	var order []string
	var orderMu sync.Mutex
	registry := newRegistry(
		testNode{name: "a", order: &order, orderMu: &orderMu},
		testNode{name: "b", order: &order, orderMu: &orderMu},
		testNode{name: "condition", output: true},
		testNode{name: "yes", order: &order, orderMu: &orderMu},
		testNode{name: "selector", output: "A"},
		testNode{name: "branchA", order: &order, orderMu: &orderMu},
	)
	engine, err := goflow.New(goflow.Config{Registry: registry, Rules: []byte(`
chain flow { THEN(a, IF(condition, yes), SWITCH(selector, {"A": branchA})) }
`)})
	if err != nil {
		t.Fatal(err)
	}
	result, err := engine.Execute(context.Background(), "flow", nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != goflow.ExecutionSucceeded {
		t.Fatalf("status = %s", result.Status)
	}
	if !reflect.DeepEqual(order, []string{"a", "yes", "branchA"}) {
		t.Fatalf("order = %#v", order)
	}
}

func TestWhenRunsInParallel(t *testing.T) {
	registry := newRegistry(
		testNode{name: "a", delay: 60 * time.Millisecond},
		testNode{name: "b", delay: 60 * time.Millisecond},
	)
	engine, err := goflow.New(goflow.Config{Registry: registry, Rules: []byte(`chain flow { WHEN(a, b) }`)})
	if err != nil {
		t.Fatal(err)
	}
	started := time.Now()
	if _, err := engine.Execute(context.Background(), "flow", nil); err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(started); elapsed >= 110*time.Millisecond {
		t.Fatalf("parallel execution took %s", elapsed)
	}
}

func TestForAndSwitch(t *testing.T) {
	registry := newRegistry(
		testNode{name: "items", output: []any{"a", "b", "c"}},
		testNode{name: "collect"},
		testNode{name: "selector", output: "missing"},
		testNode{name: "fallback"},
	)
	engine, err := goflow.New(goflow.Config{Registry: registry, MaxIterations: 3, Rules: []byte(`
chain flow { THEN(FOR(items, collect), SWITCH(selector, {"A": collect, "default": fallback})) }
`)})
	if err != nil {
		t.Fatal(err)
	}
	result, err := engine.Execute(context.Background(), "flow", nil)
	if err != nil {
		t.Fatal(err)
	}
	collected, _ := result.Context.Get("collected")
	if !reflect.DeepEqual(collected, []any{"a", "b", "c"}) {
		t.Fatalf("collected = %#v", collected)
	}
}

func TestReloadKeepsOldPlanOnFailure(t *testing.T) {
	registry := newRegistry(testNode{name: "a", output: "old"})
	engine, err := goflow.New(goflow.Config{Registry: registry, Rules: []byte(`chain flow { a }`)})
	if err != nil {
		t.Fatal(err)
	}
	if err := engine.Reload(context.Background(), []byte(`chain flow { unknown }`)); !errors.Is(err, goflow.ErrNodeNotFound) {
		t.Fatalf("reload error = %v", err)
	}
	result, err := engine.Execute(context.Background(), "flow", nil)
	if err != nil {
		t.Fatal(err)
	}
	if output, _ := result.Context.Result("a"); output.Output != "old" {
		t.Fatalf("old plan was not retained: %#v", output.Output)
	}
}

func TestCancellation(t *testing.T) {
	registry := newRegistry(testNode{name: "slow", delay: time.Second})
	engine, err := goflow.New(goflow.Config{Registry: registry, Rules: []byte(`chain flow { slow }`)})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, err = engine.Execute(ctx, "flow", nil)
	if !errors.Is(err, goflow.ErrExecutionTimeout) {
		t.Fatalf("error = %v", err)
	}
}

type canceledNode struct{ err error }

func (canceledNode) Name() string                                              { return "canceled" }
func (n canceledNode) Execute(context.Context, *goflow.ExecutionContext) error { return n.err }

func TestNodeCancellationPreservesContextCauseAndExecutionStatus(t *testing.T) {
	tests := []struct {
		name         string
		nodeErr      error
		executionErr error
	}{
		{name: "canceled", nodeErr: context.Canceled, executionErr: goflow.ErrExecutionCanceled},
		{name: "deadline", nodeErr: context.DeadlineExceeded, executionErr: goflow.ErrExecutionTimeout},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			registry := goflow.NewRegistry()
			if err := registry.Register("canceled", func() goflow.Node { return canceledNode{err: tt.nodeErr} }); err != nil {
				t.Fatal(err)
			}
			engine, err := goflow.New(goflow.Config{Registry: registry, Rules: []byte(`chain flow { canceled }`)})
			if err != nil {
				t.Fatal(err)
			}
			result, err := engine.Execute(context.Background(), "flow", nil)
			if !errors.Is(err, tt.nodeErr) {
				t.Fatalf("error does not preserve context cause: %v", err)
			}
			if !errors.Is(err, tt.executionErr) {
				t.Fatalf("error does not report execution cancellation: %v", err)
			}
			if result.Status != goflow.ExecutionCanceled {
				t.Fatalf("execution status = %s, want %s", result.Status, goflow.ExecutionCanceled)
			}
			if len(result.Trace) != 1 || result.Trace[0].Status != goflow.NodeCanceled {
				t.Fatalf("trace = %#v, want one canceled node", result.Trace)
			}
		})
	}
}

func TestTraceContainsNodes(t *testing.T) {
	registry := newRegistry(testNode{name: "a"}, testNode{name: "b"})
	engine, err := goflow.New(goflow.Config{Registry: registry, Rules: []byte(`chain flow { THEN(a, b) }`)})
	if err != nil {
		t.Fatal(err)
	}
	result, err := engine.Execute(context.Background(), "flow", nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range result.Trace {
		names = append(names, entry.Node)
	}
	sort.Strings(names)
	if !reflect.DeepEqual(names, []string{"a", "b"}) {
		t.Fatalf("trace nodes = %#v", names)
	}
}

type parameterNode struct{ name string }

func (n parameterNode) Name() string                                            { return n.name }
func (n parameterNode) Execute(context.Context, *goflow.ExecutionContext) error { return nil }
func (n parameterNode) ExecuteWithArgs(_ context.Context, exec *goflow.ExecutionContext, args map[string]any) error {
	exec.SetOutput(n.name, args["value"])
	return nil
}

func TestExpressionAndNodeArguments(t *testing.T) {
	registry := newRegistry(
		testNode{name: "high"},
		testNode{name: "low"},
	)
	if err := registry.Register("process", func() goflow.Node { return parameterNode{name: "process"} }); err != nil {
		t.Fatal(err)
	}
	engine, err := goflow.New(goflow.Config{Registry: registry, Rules: []byte(`
chain flow(input) { THEN(IF($input.amount >= 10, high, low), process(value = $input.amount)) }
`)})
	if err != nil {
		t.Fatal(err)
	}
	result, err := engine.Execute(context.Background(), "flow", map[string]any{"amount": 12})
	if err != nil {
		t.Fatal(err)
	}
	if result.Output != 12 {
		t.Fatalf("output = %#v", result.Output)
	}
}

func TestExecutionFileIdempotency(t *testing.T) {
	path := t.TempDir() + "/executions.json"
	store, err := goflow.OpenExecutionFile(path)
	if err != nil {
		t.Fatal(err)
	}
	registry := newRegistry(testNode{name: "finish", output: "ok"})
	engine, err := goflow.New(goflow.Config{Registry: registry, Rules: []byte(`chain flow { finish }`), ExecutionRepository: store})
	if err != nil {
		t.Fatal(err)
	}
	first, err := engine.ExecuteWithOptions(context.Background(), "flow", nil, goflow.ExecuteOptions{IdempotencyKey: "same"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := engine.ExecuteWithOptions(context.Background(), "flow", nil, goflow.ExecuteOptions{IdempotencyKey: "same"})
	if err != nil {
		t.Fatal(err)
	}
	if first.ExecutionID != second.ExecutionID {
		t.Fatalf("idempotency ids differ: %s %s", first.ExecutionID, second.ExecutionID)
	}
	reloaded, err := goflow.OpenExecutionFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := reloaded.Get(context.Background(), first.ExecutionID); err != nil {
		t.Fatal(err)
	}
}

type flakyNode struct {
	attempts *int
	mu       *sync.Mutex
}

func (flakyNode) Name() string { return "flaky" }
func (n flakyNode) Execute(context.Context, *goflow.ExecutionContext) error {
	n.mu.Lock()
	*n.attempts++
	current := *n.attempts
	n.mu.Unlock()
	if current < 2 {
		return errors.New("temporary")
	}
	return nil
}

func TestNodeRetryPolicy(t *testing.T) {
	attempts := 0
	mu := &sync.Mutex{}
	registry := goflow.NewRegistry()
	if err := registry.Register("flaky", func() goflow.Node { return flakyNode{attempts: &attempts, mu: mu} }); err != nil {
		t.Fatal(err)
	}
	engine, err := goflow.New(goflow.Config{Registry: registry, Rules: []byte(`chain flow { flaky }`), NodePolicies: map[string]goflow.RetryPolicy{"flaky": {MaxAttempts: 2}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := engine.Execute(context.Background(), "flow", nil); err != nil {
		t.Fatal(err)
	}
	if attempts != 2 {
		t.Fatalf("attempts = %d", attempts)
	}
}

// nodeWithCallCount records how many times it ran and returns the configured
// error after the first attempt.
type nodeWithCallCount struct {
	name     string
	err      error
	attempts *int
	mu       *sync.Mutex
}

func (n nodeWithCallCount) Name() string { return n.name }
func (n nodeWithCallCount) Execute(context.Context, *goflow.ExecutionContext) error {
	n.mu.Lock()
	*n.attempts++
	n.mu.Unlock()
	return n.err
}

// A context error surfaced by a node must not be retried: the engine should
// propagate it as a cancellation while still being identifiable via both the
// standard context cause and the GoFlow sentinel, and the node should be
// recorded as canceled.
func TestNodeContextErrorIsNotRetried(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		sentinel error
	}{
		{name: "canceled", err: context.Canceled, sentinel: goflow.ErrExecutionCanceled},
		{name: "deadline", err: context.DeadlineExceeded, sentinel: goflow.ErrExecutionTimeout},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			attempts := 0
			mu := &sync.Mutex{}
			registry := goflow.NewRegistry()
			if err := registry.Register("boom", func() goflow.Node { return nodeWithCallCount{name: "boom", err: tt.err, attempts: &attempts, mu: mu} }); err != nil {
				t.Fatal(err)
			}
			engine, err := goflow.New(goflow.Config{Registry: registry, Rules: []byte(`chain flow { boom }`), NodePolicies: map[string]goflow.RetryPolicy{"boom": {MaxAttempts: 3}}})
			if err != nil {
				t.Fatal(err)
			}
			result, err := engine.Execute(context.Background(), "flow", nil)
			if !errors.Is(err, tt.err) {
				t.Fatalf("error does not preserve context cause: %v", err)
			}
			if !errors.Is(err, tt.sentinel) {
				t.Fatalf("error does not report execution sentinel: %v", err)
			}
			if result.Status != goflow.ExecutionCanceled {
				t.Fatalf("execution status = %s, want %s", result.Status, goflow.ExecutionCanceled)
			}
			if len(result.Trace) != 1 || result.Trace[0].Status != goflow.NodeCanceled {
				t.Fatalf("trace = %#v, want one canceled node", result.Trace)
			}
			if attempts != 1 {
				t.Fatalf("context error was retried: attempts = %d, want 1", attempts)
			}
		})
	}
}

// A wrapped context error (as a downstream component might return it) must
// still be classified as a cancellation rather than a business failure.
func TestWrappedContextErrorIsClassifiedAsCancellation(t *testing.T) {
	registry := goflow.NewRegistry()
	if err := registry.Register("wrapped", func() goflow.Node { return canceledNode{err: fmt.Errorf("upstream gave up: %w", context.Canceled)} }); err != nil {
		t.Fatal(err)
	}
	engine, err := goflow.New(goflow.Config{Registry: registry, Rules: []byte(`chain flow { wrapped }`)})
	if err != nil {
		t.Fatal(err)
	}
	result, err := engine.Execute(context.Background(), "flow", nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error does not preserve context cause: %v", err)
	}
	if !errors.Is(err, goflow.ErrExecutionCanceled) {
		t.Fatalf("error does not report execution sentinel: %v", err)
	}
	if result.Status != goflow.ExecutionCanceled {
		t.Fatalf("execution status = %s, want %s", result.Status, goflow.ExecutionCanceled)
	}
	if len(result.Trace) != 1 || result.Trace[0].Status != goflow.NodeCanceled {
		t.Fatalf("trace = %#v, want one canceled node", result.Trace)
	}
}

// An ordinary business error must keep being retried and recorded as a failed
// node/execution — the cancellation classification must not swallow it.
func TestBusinessErrorIsRetriedAndRecordedAsFailed(t *testing.T) {
	attempts := 0
	mu := &sync.Mutex{}
	businessErr := errors.New("boom")
	registry := goflow.NewRegistry()
	if err := registry.Register("boom", func() goflow.Node {
		return nodeWithCallCount{name: "boom", err: businessErr, attempts: &attempts, mu: mu}
	}); err != nil {
		t.Fatal(err)
	}
	engine, err := goflow.New(goflow.Config{Registry: registry, Rules: []byte(`chain flow { boom }`), NodePolicies: map[string]goflow.RetryPolicy{"boom": {MaxAttempts: 3}}})
	if err != nil {
		t.Fatal(err)
	}
	result, err := engine.Execute(context.Background(), "flow", nil)
	if !errors.Is(err, businessErr) {
		t.Fatalf("error = %v, want business error", err)
	}
	if !errors.Is(err, goflow.ErrNodeFailed) {
		t.Fatalf("error does not report node failure: %v", err)
	}
	if result.Status != goflow.ExecutionFailed {
		t.Fatalf("execution status = %s, want %s", result.Status, goflow.ExecutionFailed)
	}
	if len(result.Trace) != 1 || result.Trace[0].Status != goflow.NodeFailed {
		t.Fatalf("trace = %#v, want one failed node", result.Trace)
	}
	if attempts != 3 {
		t.Fatalf("business error was not retried: attempts = %d, want 3", attempts)
	}
}

// Caller-side context cancellation must keep working: the execution is
// recorded as canceled and the error is identifiable via errors.Is.
func TestCallerContextCancelIsRecordedAsCanceled(t *testing.T) {
	registry := newRegistry(testNode{name: "slow", delay: time.Second})
	engine, err := goflow.New(goflow.Config{Registry: registry, Rules: []byte(`chain flow { slow }`)})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()
	result, err := engine.Execute(ctx, "flow", nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error does not preserve context cause: %v", err)
	}
	if !errors.Is(err, goflow.ErrExecutionCanceled) {
		t.Fatalf("error does not report execution sentinel: %v", err)
	}
	if result.Status != goflow.ExecutionCanceled {
		t.Fatalf("execution status = %s, want %s", result.Status, goflow.ExecutionCanceled)
	}
}

// A canceled execution must be persisted to the repository as canceled, both at
// the execution level and for the affected node trace.
func TestCanceledExecutionIsPersistedAsCanceled(t *testing.T) {
	store := goflow.NewMemoryExecutionRepository()
	registry := goflow.NewRegistry()
	if err := registry.Register("canceled", func() goflow.Node { return canceledNode{err: context.Canceled} }); err != nil {
		t.Fatal(err)
	}
	engine, err := goflow.New(goflow.Config{Registry: registry, Rules: []byte(`chain flow { canceled }`), ExecutionRepository: store})
	if err != nil {
		t.Fatal(err)
	}
	result, err := engine.Execute(context.Background(), "flow", nil)
	if !errors.Is(err, goflow.ErrExecutionCanceled) {
		t.Fatalf("error = %v, want ErrExecutionCanceled", err)
	}
	record, err := engine.GetExecution(context.Background(), result.ExecutionID)
	if err != nil {
		t.Fatal(err)
	}
	if record.Status != "canceled" {
		t.Fatalf("persisted status = %s, want canceled", record.Status)
	}
	if len(record.Nodes) != 1 || record.Nodes[0].Status != "canceled" {
		t.Fatalf("persisted nodes = %#v, want one canceled node", record.Nodes)
	}
}

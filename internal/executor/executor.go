package executor

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/goflow/goflow/internal/ast"
	"github.com/goflow/goflow/internal/circuitbreaker"
	"github.com/goflow/goflow/internal/concurrency"
	"github.com/goflow/goflow/internal/core"
	"github.com/goflow/goflow/internal/evaluator"
	"github.com/goflow/goflow/internal/plan"
	"github.com/goflow/goflow/internal/retry"
)

type Config struct {
	MaxConcurrency  int
	MaxIterations   int
	Retry           retry.Policy
	NodePolicies    map[string]retry.Policy
	CircuitBreakers map[string]*circuitbreaker.Breaker
	Limiter         *concurrency.Limiter
}

type Executor struct{ config Config }

func New(config Config) *Executor {
	if config.MaxConcurrency <= 0 {
		config.MaxConcurrency = 16
	}
	if config.MaxIterations <= 0 {
		config.MaxIterations = 1000
	}
	config.Retry = config.Retry.Normalize()
	if config.NodePolicies == nil {
		config.NodePolicies = make(map[string]retry.Policy)
	}
	if config.CircuitBreakers == nil {
		config.CircuitBreakers = make(map[string]*circuitbreaker.Breaker)
	}
	if config.Limiter == nil {
		config.Limiter = concurrency.New(config.MaxConcurrency)
	}
	return &Executor{config: config}
}

func (e *Executor) Execute(ctx context.Context, root *plan.Node, exec *core.ExecutionContext) error {
	return e.execute(ctx, root, exec)
}

func (e *Executor) execute(ctx context.Context, node *plan.Node, exec *core.ExecutionContext) error {
	if err := ctx.Err(); err != nil {
		return classifyContextError(err)
	}
	switch node.Kind {
	case plan.KindNode:
		return e.executeLeaf(ctx, node, exec)
	case plan.KindThen:
		for _, child := range node.Children {
			if err := e.execute(ctx, child, exec); err != nil {
				return err
			}
		}
		return nil
	case plan.KindWhen:
		return e.executeWhen(ctx, node.Children, exec)
	case plan.KindIf:
		branchStart := 0
		var conditionValue any
		if node.Value != nil {
			var err error
			conditionValue, err = evaluator.Evaluate(node.Value, exec)
			if err != nil {
				return err
			}
		} else {
			if len(node.Children) == 0 {
				return fmt.Errorf("%w: IF has no condition", core.ErrRuleValidation)
			}
			if err := e.execute(ctx, node.Children[0], exec); err != nil {
				return err
			}
			conditionResult, ok := exec.Result(node.Children[0].Name)
			if !ok {
				return fmt.Errorf("%w: IF condition %q did not produce a result", core.ErrRuleValidation, node.Children[0].Name)
			}
			conditionValue = conditionResult.Output
			branchStart = 1
		}
		condition, ok := conditionValue.(bool)
		if !ok {
			return fmt.Errorf("%w: IF condition output is %T, want bool", core.ErrRuleValidation, conditionValue)
		}
		if len(node.Children) <= branchStart {
			return fmt.Errorf("%w: IF has no true branch", core.ErrRuleValidation)
		}
		if condition {
			return e.execute(ctx, node.Children[branchStart], exec)
		}
		if len(node.Children) > branchStart+1 {
			return e.execute(ctx, node.Children[branchStart+1], exec)
		}
		return nil
	case plan.KindSwitch:
		var selectorValue any
		if node.Value != nil {
			var err error
			selectorValue, err = evaluator.Evaluate(node.Value, exec)
			if err != nil {
				return err
			}
		} else {
			if len(node.Children) == 0 {
				return fmt.Errorf("%w: SWITCH has no selector", core.ErrRuleValidation)
			}
			if err := e.execute(ctx, node.Children[0], exec); err != nil {
				return err
			}
			selectorResult, ok := exec.Result(node.Children[0].Name)
			if !ok {
				return fmt.Errorf("%w: SWITCH selector did not produce a result", core.ErrRuleValidation)
			}
			selectorValue = selectorResult.Output
		}
		key, ok := selectorValue.(string)
		if !ok {
			return fmt.Errorf("%w: SWITCH selector output is %T, want string", core.ErrRuleValidation, selectorValue)
		}
		branch := node.Cases[key]
		if branch == nil {
			branch = node.Default
		}
		if branch == nil {
			return fmt.Errorf("%w: %q", core.ErrRouteNotFound, key)
		}
		return e.execute(ctx, branch, exec)
	case plan.KindFor:
		return e.executeFor(ctx, node, exec)
	default:
		return fmt.Errorf("%w: unsupported plan kind %d", core.ErrRuleValidation, node.Kind)
	}
}

func (e *Executor) executeLeaf(ctx context.Context, node *plan.Node, exec *core.ExecutionContext) error {
	if err := e.config.Limiter.Acquire(ctx); err != nil {
		return classifyContextError(err)
	}
	defer e.config.Limiter.Release()
	policy := e.config.Retry
	if configured, ok := e.config.NodePolicies[node.Name]; ok {
		policy = configured.Normalize()
	}
	breaker := e.config.CircuitBreakers[node.Name]
	if breaker != nil {
		if err := breaker.Allow(time.Now()); err != nil {
			return fmt.Errorf("%w: node %s", core.ErrCircuitOpen, node.Name)
		}
	}
	started := time.Now()
	var err error
	attempts := 0
	for attempts = 1; attempts <= policy.MaxAttempts; attempts++ {
		arguments, argumentErr := evaluateArguments(node.Args, exec)
		if argumentErr != nil {
			err = argumentErr
			break
		}
		exec.SetArguments(node.Name, arguments)
		if parameterized, ok := node.Impl.(core.ParameterizedNode); ok {
			err = parameterized.ExecuteWithArgs(ctx, exec, arguments)
		} else {
			err = node.Impl.Execute(ctx, exec)
		}
		if isContextError(err) {
			// A downstream component may return a bare context error.
			// Classify it so both the GoFlow sentinel and the original
			// context cause stay identifiable via errors.Is instead of
			// being masked, and so the node is recorded as canceled.
			err = classifyContextError(err)
			break
		}
		if err == nil {
			break
		}
		if ctx.Err() != nil {
			err = classifyContextError(ctx.Err())
			break
		}
		if attempts < policy.MaxAttempts && policy.ShouldRetry(err) {
			if waitErr := policy.Wait(ctx, attempts); waitErr != nil {
				err = classifyContextError(waitErr)
				break
			}
		}
	}
	ended := time.Now()
	status := core.NodeSucceeded
	if err != nil {
		status = core.NodeFailed
		if isCancellationError(err) {
			status = core.NodeCanceled
		}
		if breaker != nil {
			breaker.Failure(time.Now())
		}
	} else if breaker != nil {
		breaker.Success()
	}
	result := core.NodeResult{Name: node.Name, Status: status, Attempts: attempts, Duration: ended.Sub(started), Error: err}
	if existing, ok := exec.Result(node.Name); ok {
		result.Output = existing.Output
	}
	exec.SetResult(node.Name, result)
	exec.AddTrace(core.TraceEntry{Node: node.Name, Status: status, StartedAt: started, EndedAt: ended, Duration: result.Duration, Attempts: attempts, Error: err})
	if err != nil {
		return fmt.Errorf("%w: node %s: %w", core.ErrNodeFailed, node.Name, err)
	}
	return nil
}

func (e *Executor) executeWhen(ctx context.Context, children []*plan.Node, exec *core.ExecutionContext) error {
	parallelCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	sem := make(chan struct{}, e.config.MaxConcurrency)
	var wg sync.WaitGroup
	errCh := make(chan error, len(children))
	for _, child := range children {
		child := child
		wg.Add(1)
		go func() {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
			case <-parallelCtx.Done():
				return
			}
			defer func() { <-sem }()
			if err := e.execute(parallelCtx, child, exec); err != nil {
				select {
				case errCh <- err:
					cancel()
				default:
				}
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		return err
	}
	if err := ctx.Err(); err != nil {
		return classifyContextError(err)
	}
	return nil
}

func (e *Executor) executeFor(ctx context.Context, node *plan.Node, exec *core.ExecutionContext) error {
	var itemsValue any
	bodyIndex := 0
	if node.Value != nil {
		var err error
		itemsValue, err = evaluator.Evaluate(node.Value, exec)
		if err != nil {
			return err
		}
	} else {
		if len(node.Children) < 2 {
			return fmt.Errorf("%w: FOR has no items or body", core.ErrRuleValidation)
		}
		if err := e.execute(ctx, node.Children[0], exec); err != nil {
			return err
		}
		itemsResult, ok := exec.Result(node.Children[0].Name)
		if !ok {
			return fmt.Errorf("%w: FOR items did not produce a result", core.ErrRuleValidation)
		}
		itemsValue = itemsResult.Output
		bodyIndex = 1
	}
	items, ok := toSlice(itemsValue)
	if !ok {
		return fmt.Errorf("%w: FOR items output is %T, want slice", core.ErrRuleValidation, itemsValue)
	}
	if len(items) > e.config.MaxIterations {
		return fmt.Errorf("%w: got %d, limit %d", core.ErrLoopLimit, len(items), e.config.MaxIterations)
	}
	for _, item := range items {
		if err := ctx.Err(); err != nil {
			return classifyContextError(err)
		}
		exec.Set("item", item)
		if err := e.execute(ctx, node.Children[bodyIndex], exec); err != nil {
			return err
		}
	}
	return nil
}

func evaluateArguments(arguments map[string]ast.Expr, exec *core.ExecutionContext) (map[string]any, error) {
	result := make(map[string]any, len(arguments))
	for name, expr := range arguments {
		value, err := evaluator.Evaluate(expr, exec)
		if err != nil {
			return nil, fmt.Errorf("argument %s: %w", name, err)
		}
		result[name] = value
	}
	return result, nil
}

func toSlice(value any) ([]any, bool) {
	switch items := value.(type) {
	case []any:
		return items, true
	case []string:
		result := make([]any, len(items))
		for i := range items {
			result[i] = items[i]
		}
		return result, true
	case []int:
		result := make([]any, len(items))
		for i := range items {
			result[i] = items[i]
		}
		return result, true
	default:
		return nil, false
	}
}

// isContextError reports whether err is one of the standard context errors
// (cancellation or deadline), potentially wrapped by a downstream component.
func isContextError(err error) bool {
	return err != nil && (errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded))
}

// isCancellationError reports whether err should be classified as a
// cancellation at the node level, covering both GoFlow execution sentinels
// and the underlying standard context causes.
func isCancellationError(err error) bool {
	if err == nil {
		return false
	}
	return errors.Is(err, core.ErrExecutionCanceled) ||
		errors.Is(err, core.ErrExecutionTimeout) ||
		errors.Is(err, context.Canceled) ||
		errors.Is(err, context.DeadlineExceeded)
}

// classifyContextError maps a standard context error onto the corresponding
// GoFlow execution sentinel while preserving the original cause, so callers
// can identify the failure with both errors.Is(err, context.Canceled) and
// errors.Is(err, core.ErrExecutionCanceled). Errors already carrying a GoFlow
// sentinel are returned untouched to avoid redundant wrapping; non-context
// errors are returned unchanged.
func classifyContextError(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		if errors.Is(err, core.ErrExecutionTimeout) {
			return err
		}
		return fmt.Errorf("%w: %w", core.ErrExecutionTimeout, err)
	case errors.Is(err, context.Canceled):
		if errors.Is(err, core.ErrExecutionCanceled) {
			return err
		}
		return fmt.Errorf("%w: %w", core.ErrExecutionCanceled, err)
	default:
		return err
	}
}

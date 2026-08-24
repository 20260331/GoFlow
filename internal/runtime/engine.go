package runtime

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/goflow/goflow/internal/circuitbreaker"
	"github.com/goflow/goflow/internal/compiler"
	"github.com/goflow/goflow/internal/core"
	"github.com/goflow/goflow/internal/events"
	"github.com/goflow/goflow/internal/execution"
	"github.com/goflow/goflow/internal/executor"
	"github.com/goflow/goflow/internal/lifecycle"
	"github.com/goflow/goflow/internal/metrics"
	"github.com/goflow/goflow/internal/parser"
	"github.com/goflow/goflow/internal/plan"
	"github.com/goflow/goflow/internal/retry"
)

type Config struct {
	Registry            *core.Registry
	Rules               []byte
	MaxConcurrency      int
	MaxIterations       int
	RetryAttempts       int
	RetryDelay          time.Duration
	NodePolicies        map[string]retry.Policy
	CircuitBreakers     map[string]*circuitbreaker.Breaker
	ExecutionRepository execution.Repository
	EventBus            *events.Bus
	Metrics             *metrics.Registry
}

type Engine struct {
	registry   *core.Registry
	exec       *executor.Executor
	current    atomic.Pointer[plan.Plan]
	lifecycle  lifecycle.Controller
	repository execution.Repository
	events     *events.Bus
	metrics    *metrics.Registry
}

func New(config Config) (*Engine, error) {
	if config.Registry == nil {
		config.Registry = core.NewRegistry()
	}
	e := &Engine{
		registry:   config.Registry,
		repository: config.ExecutionRepository,
		events:     config.EventBus,
		metrics:    config.Metrics,
		exec: executor.New(executor.Config{
			MaxConcurrency:  config.MaxConcurrency,
			MaxIterations:   config.MaxIterations,
			Retry:           retry.Policy{MaxAttempts: config.RetryAttempts, InitialDelay: config.RetryDelay},
			NodePolicies:    config.NodePolicies,
			CircuitBreakers: config.CircuitBreakers,
		}),
	}
	if len(config.Rules) == 0 {
		return e, nil
	}
	if err := e.Reload(context.Background(), config.Rules); err != nil {
		return nil, err
	}
	return e, nil
}

func (e *Engine) Validate(_ context.Context, rules []byte) error {
	_, err := e.compile(rules)
	return err
}

func (e *Engine) Reload(_ context.Context, rules []byte) error {
	compiled, err := e.compile(rules)
	if err != nil {
		return err
	}
	e.current.Store(compiled)
	return nil
}

func (e *Engine) Execute(ctx context.Context, chain string, input any) (*core.ExecutionResult, error) {
	return e.ExecuteWithOptions(ctx, chain, input, execution.Options{})
}

func (e *Engine) ExecuteWithOptions(ctx context.Context, chain string, input any, options execution.Options) (*core.ExecutionResult, error) {
	if err := e.lifecycle.Begin(); err != nil {
		return nil, fmt.Errorf("%w: %v", core.ErrEngineClosed, err)
	}
	defer e.lifecycle.End()
	current := e.current.Load()
	if current == nil {
		return nil, fmt.Errorf("%w: engine has no loaded rules", core.ErrRuleValidation)
	}
	definition, ok := current.Chains[chain]
	if !ok {
		return nil, fmt.Errorf("%w: %s", core.ErrChainNotFound, chain)
	}
	executionID := options.ID
	if executionID == "" {
		executionID = newExecutionID()
	}
	if e.events != nil {
		e.events.Publish(events.Event{Type: events.ExecutionStarted, ExecutionID: executionID, Chain: chain})
	}
	if e.metrics != nil {
		e.metrics.Inc("goflow_executions_started_total", map[string]string{"chain": chain})
	}
	if e.repository != nil && options.IdempotencyKey != "" {
		if existing, err := e.repository.FindByIdempotency(context.Background(), chain, options.IdempotencyKey); err == nil {
			return resultFromRecord(existing), nil
		}
	}
	if e.repository != nil {
		now := time.Now().UTC()
		record := execution.Record{ID: executionID, Chain: chain, Status: execution.Created, Input: input, IdempotencyKey: options.IdempotencyKey, CreatedAt: now, HeartbeatAt: now}
		if err := e.repository.Create(context.Background(), record); err != nil {
			if options.IdempotencyKey != "" {
				if existing, findErr := e.repository.FindByIdempotency(context.Background(), chain, options.IdempotencyKey); findErr == nil {
					return resultFromRecord(existing), nil
				}
			}
			return nil, err
		}
		record.Status, record.StartedAt = execution.Running, timePtr(now)
		_ = e.repository.Update(context.Background(), record)
	}
	execContext := core.NewExecutionContext(input)
	err := e.exec.Execute(ctx, definition.Root, execContext)
	status := core.ExecutionSucceeded
	if err != nil {
		status = executionStatusFromError(err)
	}
	result := &core.ExecutionResult{ExecutionID: executionID, Chain: chain, Status: status, Error: err, Trace: execContext.Trace(), Context: execContext}
	if output, ok := execContext.Get("output"); ok {
		result.Output = output
	} else {
		for i := len(result.Trace) - 1; i >= 0; i-- {
			if nodeResult, ok := execContext.Result(result.Trace[i].Node); ok && nodeResult.Output != nil {
				result.Output = nodeResult.Output
				break
			}
		}
	}
	if e.repository != nil {
		if record, findErr := e.repository.Get(context.Background(), executionID); findErr == nil {
			record.Status = executionStatus(status)
			record.Output = result.Output
			record.Error = errorString(err)
			record.EndedAt = timePtr(time.Now().UTC())
			record.HeartbeatAt = time.Now().UTC()
			_ = e.repository.Update(context.Background(), record)
			for _, entry := range result.Trace {
				nodeStatus := execution.Failed
				if entry.Status == core.NodeSucceeded {
					nodeStatus = execution.Succeeded
				}
				if entry.Status == core.NodeCanceled {
					nodeStatus = execution.Canceled
				}
				_ = e.repository.AppendNode(context.Background(), executionID, execution.NodeRecord{Node: entry.Node, Status: nodeStatus, Attempts: entry.Attempts, Duration: entry.Duration, StartedAt: entry.StartedAt, EndedAt: entry.EndedAt, Error: errorString(entry.Error)})
			}
		}
	}
	if e.events != nil {
		e.events.Publish(events.Event{Type: events.ExecutionFinished, ExecutionID: executionID, Chain: chain, Attributes: map[string]string{"status": string(status)}})
	}
	if e.metrics != nil {
		e.metrics.Inc("goflow_executions_finished_total", map[string]string{"chain": chain, "status": string(status)})
	}
	return result, err
}

func (e *Engine) GetExecution(ctx context.Context, id string) (execution.Record, error) {
	if e.repository == nil {
		return execution.Record{}, execution.ErrNotFound
	}
	return e.repository.Get(ctx, id)
}

func (e *Engine) ListExecutions(ctx context.Context, filter execution.Filter) ([]execution.Record, error) {
	if e.repository == nil {
		return nil, execution.ErrNotFound
	}
	return e.repository.List(ctx, filter)
}

func newExecutionID() string {
	var data [16]byte
	if _, err := rand.Read(data[:]); err == nil {
		return hex.EncodeToString(data[:])
	}
	return fmt.Sprintf("execution-%d", time.Now().UnixNano())
}
func timePtr(value time.Time) *time.Time { return &value }
func errorString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
func executionStatus(status core.ExecutionStatus) execution.Status {
	switch status {
	case core.ExecutionSucceeded:
		return execution.Succeeded
	case core.ExecutionCanceled:
		return execution.Canceled
	default:
		return execution.Failed
	}
}

// executionStatusFromError classifies the execution status for an error
// returned by the executor. Context cancellation and timeout (whether from the
// caller's context or surfaced by a node) are recorded as canceled so that
// callers can distinguish them from ordinary business failures.
func executionStatusFromError(err error) core.ExecutionStatus {
	if err == nil {
		return core.ExecutionSucceeded
	}
	if errors.Is(err, core.ErrExecutionCanceled) ||
		errors.Is(err, core.ErrExecutionTimeout) ||
		errors.Is(err, context.Canceled) ||
		errors.Is(err, context.DeadlineExceeded) {
		return core.ExecutionCanceled
	}
	return core.ExecutionFailed
}
func resultFromRecord(record execution.Record) *core.ExecutionResult {
	status := core.ExecutionFailed
	if record.Status == execution.Succeeded {
		status = core.ExecutionSucceeded
	}
	if record.Status == execution.Canceled {
		status = core.ExecutionCanceled
	}
	return &core.ExecutionResult{ExecutionID: record.ID, Chain: record.Chain, Status: status, Output: record.Output, Context: core.NewExecutionContext(record.Input)}
}

func (e *Engine) Close(ctx context.Context) error { return e.lifecycle.Close(ctx) }

func (e *Engine) compile(rules []byte) (*plan.Plan, error) {
	doc, err := parser.Parse(string(rules))
	if err != nil {
		return nil, err
	}
	return compiler.New(e.registry).Compile(doc)
}

func (e *Engine) Registry() *core.Registry { return e.registry }

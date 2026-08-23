package goflow

import (
	"context"
	"time"

	"github.com/goflow/goflow/internal/backoff"
	"github.com/goflow/goflow/internal/circuitbreaker"
	"github.com/goflow/goflow/internal/core"
	"github.com/goflow/goflow/internal/events"
	"github.com/goflow/goflow/internal/execution"
	"github.com/goflow/goflow/internal/metrics"
	"github.com/goflow/goflow/internal/retry"
	internalruntime "github.com/goflow/goflow/internal/runtime"
	"github.com/goflow/goflow/internal/storage"
	"github.com/goflow/goflow/internal/versioning"
)

type Node = core.Node
type ParameterizedNode = core.ParameterizedNode
type NodeFactory = core.NodeFactory
type Registry = core.Registry
type ExecutionContext = core.ExecutionContext
type ExecutionResult = core.ExecutionResult
type NodeResult = core.NodeResult
type TraceEntry = core.TraceEntry
type NodeStatus = core.NodeStatus
type ExecutionStatus = core.ExecutionStatus
type ExecutionRecord = execution.Record
type ExecutionFilter = execution.Filter
type ExecutionRepository = execution.Repository
type ExecuteOptions = execution.Options
type Event = events.Event
type EventBus = events.Bus
type MetricsRegistry = metrics.Registry
type RuleRepository = versioning.Repository
type RuleSet = versioning.RuleSet
type RuleVersion = versioning.RuleVersion

type RetryPolicy struct {
	MaxAttempts  int
	Backoff      string
	InitialDelay time.Duration
	MaxDelay     time.Duration
}

type CircuitBreakerConfig struct {
	FailureThreshold int
	ResetTimeout     time.Duration
}

const (
	NodeSucceeded = core.NodeSucceeded
	NodeFailed    = core.NodeFailed
	NodeSkipped   = core.NodeSkipped
	NodeCanceled  = core.NodeCanceled

	ExecutionSucceeded = core.ExecutionSucceeded
	ExecutionFailed    = core.ExecutionFailed
	ExecutionCanceled  = core.ExecutionCanceled
)

var (
	ErrInvalidNodeName   = core.ErrInvalidNodeName
	ErrNilNodeFactory    = core.ErrNilNodeFactory
	ErrDuplicateNode     = core.ErrDuplicateNode
	ErrNodeNotFound      = core.ErrNodeNotFound
	ErrNilNode           = core.ErrNilNode
	ErrChainNotFound     = core.ErrChainNotFound
	ErrRuleSyntax        = core.ErrRuleSyntax
	ErrRuleValidation    = core.ErrRuleValidation
	ErrExecutionTimeout  = core.ErrExecutionTimeout
	ErrExecutionCanceled = core.ErrExecutionCanceled
	ErrNodeFailed        = core.ErrNodeFailed
	ErrRouteNotFound     = core.ErrRouteNotFound
	ErrLoopLimit         = core.ErrLoopLimit
	ErrCircuitOpen       = core.ErrCircuitOpen
	ErrEngineClosed      = core.ErrEngineClosed
)

type Config struct {
	Registry            *Registry
	Rules               []byte
	MaxConcurrency      int
	MaxIterations       int
	RetryAttempts       int
	RetryDelay          time.Duration
	NodePolicies        map[string]RetryPolicy
	CircuitBreakers     map[string]CircuitBreakerConfig
	ExecutionRepository ExecutionRepository
	EventBus            *EventBus
	Metrics             *MetricsRegistry
}

type Engine struct{ inner *internalruntime.Engine }

func NewRegistry() *Registry { return core.NewRegistry() }

func OpenExecutionFile(path string) (*execution.FileRepository, error) {
	return execution.OpenFile(path)
}
func NewMemoryExecutionRepository() *execution.MemoryRepository {
	return execution.NewMemoryRepository()
}
func OpenRuleFile(path string) (*storage.FileRepository, error) { return storage.OpenFile(path) }
func NewMemoryRuleRepository() *versioning.MemoryRepository     { return versioning.NewMemoryRepository() }

func New(config Config) (*Engine, error) {
	inner, err := internalruntime.New(internalruntime.Config{
		Registry:            config.Registry,
		Rules:               config.Rules,
		MaxConcurrency:      config.MaxConcurrency,
		MaxIterations:       config.MaxIterations,
		RetryAttempts:       config.RetryAttempts,
		RetryDelay:          config.RetryDelay,
		NodePolicies:        convertPolicies(config.NodePolicies),
		CircuitBreakers:     convertBreakers(config.CircuitBreakers),
		ExecutionRepository: config.ExecutionRepository,
		EventBus:            config.EventBus,
		Metrics:             config.Metrics,
	})
	if err != nil {
		return nil, err
	}
	return &Engine{inner: inner}, nil
}

func (e *Engine) Validate(ctx context.Context, rules []byte) error {
	return e.inner.Validate(ctx, rules)
}

func (e *Engine) Reload(ctx context.Context, rules []byte) error {
	return e.inner.Reload(ctx, rules)
}

func (e *Engine) Execute(ctx context.Context, chain string, input any) (*ExecutionResult, error) {
	return e.inner.Execute(ctx, chain, input)
}

func (e *Engine) ExecuteWithOptions(ctx context.Context, chain string, input any, options ExecuteOptions) (*ExecutionResult, error) {
	return e.inner.ExecuteWithOptions(ctx, chain, input, options)
}

func (e *Engine) GetExecution(ctx context.Context, id string) (ExecutionRecord, error) {
	return e.inner.GetExecution(ctx, id)
}

func (e *Engine) FindExecutionByIdempotency(ctx context.Context, chain, key string) (ExecutionRecord, error) {
	return e.inner.FindExecutionByIdempotency(ctx, chain, key)
}

func (e *Engine) ListExecutions(ctx context.Context, filter ExecutionFilter) ([]ExecutionRecord, error) {
	return e.inner.ListExecutions(ctx, filter)
}

func (e *Engine) Close(ctx context.Context) error { return e.inner.Close(ctx) }

func (e *Engine) Registry() *Registry { return e.inner.Registry() }

func convertPolicies(input map[string]RetryPolicy) map[string]retry.Policy {
	result := make(map[string]retry.Policy, len(input))
	for name, policy := range input {
		result[name] = retry.Policy{
			MaxAttempts:  policy.MaxAttempts,
			Strategy:     backoff.Strategy(policy.Backoff),
			InitialDelay: policy.InitialDelay,
			MaxDelay:     policy.MaxDelay,
		}
	}
	return result
}

func convertBreakers(input map[string]CircuitBreakerConfig) map[string]*circuitbreaker.Breaker {
	result := make(map[string]*circuitbreaker.Breaker, len(input))
	for name, config := range input {
		result[name] = circuitbreaker.New(config.FailureThreshold, config.ResetTimeout)
	}
	return result
}

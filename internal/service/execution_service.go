package service

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/goflow/goflow/internal/execution"
	"github.com/goflow/goflow/pkg/goflow"
)

type ExecutionService struct {
	Engine *goflow.Engine

	mu      sync.RWMutex
	active  map[string]context.CancelFunc
	results map[string]*goflow.ExecutionResult
}

func NewExecutionService(engine *goflow.Engine) *ExecutionService {
	return &ExecutionService{Engine: engine, active: make(map[string]context.CancelFunc), results: make(map[string]*goflow.ExecutionResult)}
}

func (s *ExecutionService) Start(ctx context.Context, chain string, input any, idempotencyKey string) (string, error) {
	if existing, err := s.Engine.FindExecutionByIdempotency(ctx, chain, idempotencyKey); err == nil && existing.Status != execution.Running {
		return existing.ID, nil
	}
	id := newID()
	// A request only starts the execution; its lifetime must not be tied to the
	// HTTP connection that created it.
	runContext, cancel := context.WithCancel(context.Background())
	s.mu.Lock()
	s.active[id] = cancel
	s.mu.Unlock()
	go func() {
		result, _ := s.Engine.ExecuteWithOptions(runContext, chain, input, goflow.ExecuteOptions{ID: id, IdempotencyKey: idempotencyKey})
		s.mu.Lock()
		delete(s.active, id)
		s.results[id] = result
		s.mu.Unlock()
	}()
	return id, nil
}

func (s *ExecutionService) Cancel(id string) error {
	s.mu.RLock()
	cancel, ok := s.active[id]
	s.mu.RUnlock()
	if !ok {
		return execution.ErrNotFound
	}
	cancel()
	return nil
}

func (s *ExecutionService) Get(ctx context.Context, id string) (goflow.ExecutionRecord, error) {
	if record, err := s.Engine.GetExecution(ctx, id); err == nil {
		return record, nil
	}
	s.mu.RLock()
	result, ok := s.results[id]
	s.mu.RUnlock()
	if !ok || result == nil {
		return goflow.ExecutionRecord{}, execution.ErrNotFound
	}
	status := execution.Failed
	if result.Status == goflow.ExecutionSucceeded {
		status = execution.Succeeded
	}
	if result.Status == goflow.ExecutionCanceled {
		status = execution.Canceled
	}
	return goflow.ExecutionRecord{ID: id, Chain: result.Chain, Status: status, Output: result.Output, Error: errorText(result.Error), Nodes: traceNodes(result.Trace)}, nil
}

func (s *ExecutionService) List(ctx context.Context, filter goflow.ExecutionFilter) ([]goflow.ExecutionRecord, error) {
	return s.Engine.ListExecutions(ctx, filter)
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
func traceNodes(trace []goflow.TraceEntry) []execution.NodeRecord {
	result := make([]execution.NodeRecord, 0, len(trace))
	for _, item := range trace {
		status := execution.Failed
		if item.Status == goflow.NodeSucceeded {
			status = execution.Succeeded
		}
		if item.Status == goflow.NodeCanceled {
			status = execution.Canceled
		}
		result = append(result, execution.NodeRecord{Node: item.Node, Status: status, Attempts: item.Attempts, Duration: item.Duration, StartedAt: item.StartedAt, EndedAt: item.EndedAt, Error: errorText(item.Error)})
	}
	return result
}

var sequence uint64

func newID() string { return fmt.Sprintf("api-%d", atomic.AddUint64(&sequence, 1)) }

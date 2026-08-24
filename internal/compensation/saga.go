package compensation

import (
	"context"
	"fmt"
	"sync"
)

type Step struct {
	Name       string
	Execute    func(context.Context) error
	Compensate func(context.Context) error
}

type Result struct {
	Completed          []string
	Compensated        []string
	CompensationErrors map[string]error
}

type Saga struct {
	mu    sync.Mutex
	steps []Step
}

func New() *Saga { return &Saga{} }

func (s *Saga) Add(step Step) error {
	if step.Name == "" || step.Execute == nil {
		return fmt.Errorf("invalid saga step")
	}
	s.mu.Lock()
	s.steps = append(s.steps, step)
	s.mu.Unlock()
	return nil
}

func (s *Saga) Run(ctx context.Context) (Result, error) {
	s.mu.Lock()
	steps := append([]Step(nil), s.steps...)
	s.mu.Unlock()
	result := Result{CompensationErrors: make(map[string]error)}
	for _, step := range steps {
		if err := step.Execute(ctx); err != nil {
			compensate(context.Background(), steps, result)
			return result, fmt.Errorf("saga step %s: %w", step.Name, err)
		}
		result.Completed = append(result.Completed, step.Name)
	}
	return result, nil
}

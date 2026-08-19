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
			compensate(ctx, steps, result)
			return result, fmt.Errorf("saga step %s: %w", step.Name, err)
		}
		result.Completed = append(result.Completed, step.Name)
	}
	return result, nil
}

func compensate(ctx context.Context, steps []Step, result Result) {
	for index := len(result.Completed) - 1; index >= 0; index-- {
		name := result.Completed[index]
		for _, step := range steps {
			if step.Name != name || step.Compensate == nil {
				continue
			}
			if err := step.Compensate(ctx); err != nil {
				result.CompensationErrors[name] = err
			} else {
				result.Compensated = append(result.Compensated, name)
			}
		}
	}
}

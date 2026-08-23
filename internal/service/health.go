package service

import (
	"context"
	"time"
)

type Health struct {
	Name      string            `json:"name"`
	Ready     bool              `json:"ready"`
	CheckedAt time.Time         `json:"checked_at"`
	Details   map[string]string `json:"details,omitempty"`
}

func (s *ExecutionService) Health(_ context.Context) Health {
	ready := s != nil && s.Engine != nil
	engine := "available"
	if ready && s.Engine.Closed() {
		ready = false
		engine = "closed"
	} else if !ready {
		engine = "unavailable"
	}
	details := map[string]string{"engine": engine}
	return Health{Name: "goflow", Ready: ready, CheckedAt: time.Now().UTC(), Details: details}
}

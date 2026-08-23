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
	if ready && s.Engine.Closed() {
		ready = false
	}
	details := map[string]string{}
	if !ready {
		details["engine"] = "unavailable"
	} else {
		details["engine"] = "available"
	}
	return Health{Name: "goflow", Ready: ready, CheckedAt: time.Now().UTC(), Details: details}
}

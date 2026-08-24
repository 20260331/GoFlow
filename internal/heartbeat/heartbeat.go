package heartbeat

import (
	"context"
	"time"

	"github.com/goflow/goflow/internal/execution"
)

type Monitor struct {
	Repository execution.Repository
	Interval   time.Duration
	StaleAfter time.Duration
}

func (m Monitor) Run(ctx context.Context) error {
	interval := m.Interval
	if interval <= 0 {
		interval = time.Second
	}
	staleAfter := m.StaleAfter
	if staleAfter <= 0 {
		staleAfter = time.Minute
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := m.scan(ctx, staleAfter); err != nil {
				return err
			}
		}
	}
}

func (m Monitor) scan(ctx context.Context, staleAfter time.Duration) error {
	records, err := m.Repository.List(ctx, execution.Filter{Status: execution.Running})
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	for _, record := range records {
		if now.Sub(record.HeartbeatAt) > staleAfter {
			if record.Status != execution.Running {
				continue
			}
			record.Status = execution.Paused
			record.Error = "heartbeat expired"
			if err := m.Repository.Update(ctx, record); err != nil {
				return err
			}
		}
	}
	return nil
}

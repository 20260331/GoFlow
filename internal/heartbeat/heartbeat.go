package heartbeat

import (
	"context"
	"errors"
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
		if now.Sub(record.HeartbeatAt) <= staleAfter {
			continue
		}
		// The List snapshot may be stale by the time we write back: the
		// execution could have transitioned to a terminal state between the
		// List and the Update. Re-read the current record and only pause it
		// when it is still running and its heartbeat is still expired.
		current, err := m.Repository.Get(ctx, record.ID)
		if err != nil {
			if errors.Is(err, execution.ErrNotFound) {
				continue
			}
			return err
		}
		if current.Status != execution.Running {
			continue
		}
		if now.Sub(current.HeartbeatAt) <= staleAfter {
			continue
		}
		current.Status = execution.Paused
		current.Error = "heartbeat expired"
		if err := m.Repository.Update(ctx, current); err != nil {
			return err
		}
	}
	return nil
}

package recovery

import (
	"context"
	"errors"
	"time"

	"github.com/goflow/goflow/internal/execution"
)

type Scanner struct {
	Repository execution.Repository
	StaleAfter time.Duration
}

func (s Scanner) Scan(ctx context.Context) ([]execution.Record, error) {
	records, err := s.Repository.List(ctx, execution.Filter{Status: execution.Running})
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	result := make([]execution.Record, 0)
	for _, record := range records {
		if now.Sub(record.HeartbeatAt) >= s.StaleAfter {
			result = append(result, record)
		}
	}
	return result, nil
}

func (s Scanner) PauseStale(ctx context.Context) (int, error) {
	records, err := s.Scan(ctx)
	if err != nil {
		return 0, err
	}
	paused := 0
	for _, record := range records {
		// The Scan snapshot may be stale by the time we write back: the
		// execution could have transitioned to a terminal state between the
		// List and the Update. Re-read the current record and only pause it
		// when it is still running and its heartbeat is still expired.
		current, err := s.Repository.Get(ctx, record.ID)
		if err != nil {
			if errors.Is(err, execution.ErrNotFound) {
				continue
			}
			return paused, err
		}
		if current.Status != execution.Running {
			continue
		}
		if time.Now().UTC().Sub(current.HeartbeatAt) < s.StaleAfter {
			continue
		}
		current.Status = execution.Paused
		current.Error = "paused by recovery scanner"
		if err := s.Repository.Update(ctx, current); err != nil {
			return paused, err
		}
		paused++
	}
	return paused, nil
}

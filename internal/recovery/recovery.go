package recovery

import (
	"context"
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
	for _, record := range records {
		if record.Status != execution.Running {
			continue
		}
		record.Status = execution.Paused
		record.Error = "paused by recovery scanner"
		if err := s.Repository.Update(ctx, record); err != nil {
			return 0, err
		}
	}
	return len(records), nil
}

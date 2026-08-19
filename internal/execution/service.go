package execution

import (
	"context"
	"fmt"
	"time"
)

type Service struct{ Repository Repository }

func (s Service) Transition(ctx context.Context, id string, next Status, reason string) (Record, error) {
	record, err := s.Repository.Get(ctx, id)
	if err != nil {
		return Record{}, err
	}
	if !CanTransition(record.Status, next) {
		return Record{}, fmt.Errorf("%w: %s -> %s", ErrInvalidState, record.Status, next)
	}
	record.Status, record.Error, record.HeartbeatAt = next, reason, time.Now().UTC()
	if next == Running && record.StartedAt == nil {
		now := time.Now().UTC()
		record.StartedAt = &now
	}
	if next == Succeeded || next == Failed || next == Canceled {
		now := time.Now().UTC()
		record.EndedAt = &now
	}
	if err := s.Repository.Update(ctx, record); err != nil {
		return Record{}, err
	}
	return record, nil
}

func (s Service) Heartbeat(ctx context.Context, id string) error {
	record, err := s.Repository.Get(ctx, id)
	if err != nil {
		return err
	}
	record.HeartbeatAt = time.Now().UTC()
	return s.Repository.Update(ctx, record)
}

func (s Service) Resume(ctx context.Context, id string) (Record, error) {
	return s.Transition(ctx, id, Running, "resumed")
}

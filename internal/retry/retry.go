package retry

import (
	"context"
	"time"

	"github.com/goflow/goflow/internal/backoff"
)

type Policy struct {
	MaxAttempts  int
	Strategy     backoff.Strategy
	InitialDelay time.Duration
	MaxDelay     time.Duration
	RetryIf      func(error) bool
}

func (p Policy) Normalize() Policy {
	if p.MaxAttempts <= 0 {
		p.MaxAttempts = 1
	}
	if p.Strategy == "" {
		p.Strategy = backoff.Fixed
	}
	return p
}

func (p Policy) ShouldRetry(err error) bool {
	return p.RetryIf == nil || p.RetryIf(err)
}

func (p Policy) Wait(ctx context.Context, attempt int) error {
	delay := backoff.Delay(p.Strategy, p.InitialDelay, p.MaxDelay, attempt)
	if delay <= 0 {
		return nil
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	// Observe cancellation while waiting so a context cancel during the
	// backoff ends the wait immediately instead of running out the timer.
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

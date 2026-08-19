package concurrency

import (
	"context"
	"sync"
)

type Limiter struct {
	capacity int
	sem      chan struct{}
	mu       sync.RWMutex
	closed   bool
}

func New(capacity int) *Limiter {
	if capacity <= 0 {
		capacity = 1
	}
	return &Limiter{capacity: capacity, sem: make(chan struct{}, capacity)}
}

func (l *Limiter) Acquire(ctx context.Context) error {
	l.mu.RLock()
	closed := l.closed
	l.mu.RUnlock()
	if closed {
		return context.Canceled
	}
	select {
	case l.sem <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (l *Limiter) Release() {
	select {
	case <-l.sem:
	default:
	}
}

func (l *Limiter) Close() {
	l.mu.Lock()
	l.closed = true
	l.mu.Unlock()
}

func (l *Limiter) Capacity() int { return l.capacity }

package circuitbreaker

import (
	"errors"
	"sync"
	"time"
)

var ErrOpen = errors.New("circuit breaker is open")

type State string

const (
	Closed   State = "closed"
	Open     State = "open"
	HalfOpen State = "half_open"
)

type Breaker struct {
	mu            sync.Mutex
	failureLimit  int
	resetTimeout  time.Duration
	failures      int
	state         State
	openedAt      time.Time
	probeInFlight bool
}

func New(failureLimit int, resetTimeout time.Duration) *Breaker {
	if failureLimit <= 0 {
		failureLimit = 5
	}
	if resetTimeout <= 0 {
		resetTimeout = time.Second
	}
	return &Breaker{failureLimit: failureLimit, resetTimeout: resetTimeout, state: Closed}
}

func (b *Breaker) Allow(now time.Time) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	switch b.state {
	case Closed:
		return nil
	case Open:
		if !b.cooldownElapsed(now) {
			return ErrOpen
		}
		b.enterHalfOpen()
		return nil
	case HalfOpen:
		if b.probeInFlight {
			return ErrOpen
		}
		b.probeInFlight = true
		return nil
	default:
		return ErrOpen
	}
}

func (b *Breaker) Success() {
	b.mu.Lock()
	b.failures = 0
	b.state = Closed
	b.probeInFlight = false
	b.mu.Unlock()
}

func (b *Breaker) Failure(now time.Time) {
	b.mu.Lock()
	b.probeInFlight = false
	if b.state == HalfOpen {
		// A half-open probe failed: re-open the breaker and restart the
		// full cooldown from this failure, not from the original open.
		b.reopen(now)
		b.mu.Unlock()
		return
	}
	if b.failures+1 >= b.failureLimit {
		b.reopen(now)
	} else {
		b.failures++
	}
	b.mu.Unlock()
}

func (b *Breaker) State() State {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.state
}

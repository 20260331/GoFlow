package circuitbreaker

import "time"

func (b *Breaker) cooldownElapsed(now time.Time) bool {
	return now.Sub(b.openedAt) > b.resetTimeout
}

func (b *Breaker) enterHalfOpen() {
	b.state = HalfOpen
	b.probeInFlight = true
}

func (b *Breaker) reopen(now time.Time) {
	b.state = Open
	b.openedAt = now
}

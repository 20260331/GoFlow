package circuitbreaker

import "time"

// cooldownElapsed reports whether the cooldown period that started at
// openedAt has fully elapsed by now. The boundary is inclusive: a request
// arriving exactly at openedAt+resetTimeout is permitted to probe.
func (b *Breaker) cooldownElapsed(now time.Time) bool {
	return now.Sub(b.openedAt) >= b.resetTimeout
}

func (b *Breaker) enterHalfOpen() {
	b.state = HalfOpen
	b.probeInFlight = true
}

func (b *Breaker) reopen(now time.Time) {
	b.state = Open
	b.openedAt = now
}

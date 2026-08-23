package circuitbreaker

import (
	"errors"
	"testing"
	"time"
)

func TestBug017_HalfOpenProbeFailureStartsNewCooldown(t *testing.T) {
	breaker := New(1, 10*time.Second)
	openedAt := time.Date(2026, time.August, 23, 12, 0, 0, 0, time.UTC)
	breaker.Failure(openedAt)

	probeAt := openedAt.Add(10 * time.Second)
	if err := breaker.Allow(probeAt); err != nil {
		t.Fatalf("Allow at reset boundary = %v, want probe to be allowed", err)
	}
	if state := breaker.State(); state != HalfOpen {
		t.Fatalf("state after cooldown = %s, want %s", state, HalfOpen)
	}

	breaker.Failure(probeAt)
	if state := breaker.State(); state != Open {
		t.Fatalf("state after failed probe = %s, want %s", state, Open)
	}
	if err := breaker.Allow(probeAt.Add(time.Nanosecond)); !errors.Is(err, ErrOpen) {
		t.Fatalf("Allow immediately after failed probe = %v, want ErrOpen", err)
	}
	if err := breaker.Allow(probeAt.Add(10 * time.Second)); err != nil {
		t.Fatalf("Allow after new cooldown = %v, want probe to be allowed", err)
	}
}

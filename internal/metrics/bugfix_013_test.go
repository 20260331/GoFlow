package metrics

import (
	"testing"
	"time"
)

func TestTimerKeepsLabelSnapshot(t *testing.T) {
	registry := NewRegistry()
	labels := map[string]string{"route": "before"}
	timer := registry.StartTimer("request", labels)
	labels["route"] = "after"
	timer.Observe()

	snapshot := registry.Snapshot()
	if snapshot["request_observations_total{route=before}"] != 1 {
		t.Fatalf("snapshot = %#v, want the label value captured at StartTimer", snapshot)
	}
	if snapshot["request_observations_total{route=after}"] != 0 {
		t.Fatalf("snapshot = %#v, timer used labels mutated after StartTimer", snapshot)
	}
}

func TestIncDoesNotRetainCallerLabels(t *testing.T) {
	registry := NewRegistry()
	labels := map[string]string{"route": "before"}
	registry.Inc("requests", labels)
	labels["route"] = "after"
	registry.Inc("requests", labels)

	snapshot := registry.Snapshot()
	if snapshot["requests{route=before}"] != 1 || snapshot["requests{route=after}"] != 1 {
		t.Fatalf("snapshot = %#v, want independent label keys", snapshot)
	}
}

func TestTimerObserveRemainsUsableWithNilRegistry(t *testing.T) {
	start := time.Now()
	if (&Timer{started: start}).Observe() < 0 {
		t.Fatal("timer duration must not be negative")
	}
}

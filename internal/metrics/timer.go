package metrics

import "time"

type Timer struct {
	registry *Registry
	name     string
	labels   map[string]string
	started  time.Time
}

func (r *Registry) StartTimer(name string, labels map[string]string) *Timer {
	return &Timer{registry: r, name: name, labels: snapshotLabels(labels), started: time.Now()}
}

func (t *Timer) Observe() time.Duration {
	duration := time.Since(t.started)
	if t.registry != nil {
		t.registry.Inc(t.name+"_observations_total", t.labels)
	}
	return duration
}

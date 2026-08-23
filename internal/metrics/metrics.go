package metrics

import (
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"sync"
)

type Counter struct{ value uint64 }

func (c *Counter) Add(value uint64) { c.value += value }
func (c *Counter) Value() uint64    { return c.value }

type Registry struct {
	mu       sync.Mutex
	counters map[string]*Counter
}

func NewRegistry() *Registry { return &Registry{counters: make(map[string]*Counter)} }

func (r *Registry) Inc(name string, labels map[string]string) {
	key := metricKey(name, snapshotLabels(labels))
	r.mu.Lock()
	counter := r.counters[key]
	if counter == nil {
		counter = &Counter{}
		r.counters[key] = counter
	}
	counter.Add(1)
	r.mu.Unlock()
}

func (r *Registry) Snapshot() map[string]uint64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	result := make(map[string]uint64, len(r.counters))
	for name, counter := range r.counters {
		result[name] = counter.Value()
	}
	return result
}

func (r *Registry) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	snapshot := r.Snapshot()
	names := make([]string, 0, len(snapshot))
	for name := range snapshot {
		names = append(names, name)
	}
	sort.Strings(names)
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	for _, name := range names {
		_, _ = fmt.Fprintf(w, "%s %s\n", name, strconv.FormatUint(snapshot[name], 10))
	}
}

func metricKey(name string, labels map[string]string) string {
	if len(labels) == 0 {
		return name
	}
	keys := make([]string, 0, len(labels))
	for key := range labels {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	result := name + "{"
	for index, key := range keys {
		if index > 0 {
			result += ","
		}
		result += key + "=" + labels[key]
	}
	return result + "}"
}

// snapshotLabels freezes caller-owned labels for deferred metrics. Callers may
// mutate or reuse the map after handing it off, so the registry keeps its own
// private copy rather than retaining the caller's reference. A nil map is
// preserved (metricKey collapses an empty label set to the bare name).
func snapshotLabels(labels map[string]string) map[string]string {
	if labels == nil {
		return nil
	}
	result := make(map[string]string, len(labels))
	for key, value := range labels {
		result[key] = value
	}
	return result
}

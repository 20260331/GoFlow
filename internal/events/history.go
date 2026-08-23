package events

import (
	"sync"
)

type History struct {
	mu     sync.RWMutex
	limit  int
	events []Event
}

func NewHistory(limit int) *History {
	if limit <= 0 {
		limit = 1000
	}
	return &History{limit: limit}
}
func (h *History) Handler() Handler {
	return func(event Event) {
		event.Attributes = cloneAttributes(event.Attributes)
		h.mu.Lock()
		h.events = append(h.events, event)
		if len(h.events) > h.limit {
			h.events = h.events[len(h.events)-h.limit:]
		}
		h.mu.Unlock()
	}
}
func (h *History) List() []Event {
	h.mu.RLock()
	defer h.mu.RUnlock()
	result := make([]Event, len(h.events))
	for i, event := range h.events {
		event.Attributes = cloneAttributes(event.Attributes)
		result[i] = event
	}
	return result
}

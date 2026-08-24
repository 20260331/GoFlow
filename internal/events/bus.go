package events

import (
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

const (
	ExecutionStarted  = "execution.started"
	ExecutionFinished = "execution.finished"
	NodeStarted       = "node.started"
	NodeFinished      = "node.finished"
	RulePublished     = "rule.published"
	RuleRolledBack    = "rule.rolled_back"
)

type Event struct {
	ID          string            `json:"id"`
	Type        string            `json:"type"`
	ExecutionID string            `json:"execution_id,omitempty"`
	Chain       string            `json:"chain,omitempty"`
	Node        string            `json:"node,omitempty"`
	OccurredAt  time.Time         `json:"occurred_at"`
	Attributes  map[string]string `json:"attributes,omitempty"`
}

type Handler func(Event)

type Bus struct {
	mu       sync.RWMutex
	handlers map[int]Handler
	nextID   int
}

func NewBus() *Bus { return &Bus{handlers: make(map[int]Handler)} }

func (b *Bus) Subscribe(handler Handler) func() {
	b.mu.Lock()
	id := b.nextID
	b.nextID++
	b.handlers[id] = handler
	b.mu.Unlock()
	return func() { b.mu.Lock(); delete(b.handlers, id); b.mu.Unlock() }
}

func (b *Bus) Publish(event Event) {
	if event.ID == "" {
		event.ID = eventID()
	}
	if event.OccurredAt.IsZero() {
		event.OccurredAt = time.Now().UTC()
	}
	// Take a snapshot of the current subscribers while holding the read lock,
	// then dispatch outside the lock. Callbacks are free to Subscribe or to
	// unsubscribe themselves (or one another) without deadlocking on b.mu,
	// and dispatch sees exactly the subscribers that existed when Publish
	// began — concurrent mutations do not change this delivery.
	b.mu.RLock()
	handlers := make([]Handler, 0, len(b.handlers))
	for _, handler := range b.handlers {
		handlers = append(handlers, handler)
	}
	b.mu.RUnlock()
	for _, handler := range handlers {
		func() { defer func() { _ = recover() }(); handler(event) }()
	}
}

var eventSequence uint64

func eventID() string {
	return time.Now().UTC().Format("20060102T150405.000000000") + "-" + strconv.FormatUint(atomic.AddUint64(&eventSequence, 1), 10)
}

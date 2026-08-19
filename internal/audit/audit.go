package audit

import (
	"context"
	"sync"
	"time"
)

type Entry struct {
	ID        string    `json:"id"`
	Action    string    `json:"action"`
	Resource  string    `json:"resource"`
	Actor     string    `json:"actor"`
	Detail    string    `json:"detail"`
	CreatedAt time.Time `json:"created_at"`
}

type Store struct {
	mu      sync.RWMutex
	entries []Entry
}

func NewStore() *Store { return &Store{} }
func (s *Store) Add(_ context.Context, entry Entry) {
	s.mu.Lock()
	if entry.CreatedAt.IsZero() {
		entry.CreatedAt = time.Now().UTC()
	}
	s.entries = append(s.entries, entry)
	s.mu.Unlock()
}
func (s *Store) List(_ context.Context, limit int) []Entry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := append([]Entry(nil), s.entries...)
	if limit > 0 && len(result) > limit {
		result = result[len(result)-limit:]
	}
	return result
}

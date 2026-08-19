package idempotency

import (
	"sync"
	"time"
)

type Claim struct {
	Chain       string
	Key         string
	ExecutionID string
	CreatedAt   time.Time
}

type Store struct {
	mu     sync.Mutex
	claims map[string]Claim
}

func NewStore() *Store { return &Store{claims: make(map[string]Claim)} }

func (s *Store) Claim(chain, key, executionID string) (Claim, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	identity := chain + "\x00" + key
	if existing, ok := s.claims[identity]; ok {
		return existing, false
	}
	claim := Claim{Chain: chain, Key: key, ExecutionID: executionID, CreatedAt: time.Now().UTC()}
	s.claims[identity] = claim
	return claim, true
}

func (s *Store) Release(chain, key string) {
	s.mu.Lock()
	delete(s.claims, chain+"\x00"+key)
	s.mu.Unlock()
}

func (s *Store) Size() int { s.mu.Lock(); defer s.mu.Unlock(); return len(s.claims) }

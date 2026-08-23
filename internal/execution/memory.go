package execution

import (
	"context"
	"sort"
	"sync"
	"time"
)

type MemoryRepository struct {
	mu      sync.RWMutex
	records map[string]Record
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{records: make(map[string]Record)}
}

func (r *MemoryRepository) Create(_ context.Context, record Record) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if record.IdempotencyKey != "" {
		for _, existing := range r.records {
			if existing.Chain == record.Chain && existing.IdempotencyKey == record.IdempotencyKey {
				return ErrIdempotencyClaim
			}
		}
	}
	if _, exists := r.records[record.ID]; exists {
		return ErrIdempotencyClaim
	}
	r.records[record.ID] = record
	return nil
}

func (r *MemoryRepository) Get(_ context.Context, id string) (Record, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	record, ok := r.records[id]
	if !ok {
		return Record{}, ErrNotFound
	}
	return cloneRecord(record), nil
}

func (r *MemoryRepository) Update(_ context.Context, record Record) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.records[record.ID]; !ok {
		return ErrNotFound
	}
	record.Revision++
	r.records[record.ID] = cloneRecord(record)
	return nil
}

func (r *MemoryRepository) AppendNode(_ context.Context, id string, node NodeRecord) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	record, ok := r.records[id]
	if !ok {
		return ErrNotFound
	}
	record.Nodes = append(record.Nodes, node)
	record.Revision++
	r.records[id] = record
	return nil
}

func (r *MemoryRepository) FindByIdempotency(_ context.Context, chain, key string) (Record, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, record := range r.records {
		if record.Chain == chain && record.IdempotencyKey == key {
			return cloneRecord(record), nil
		}
	}
	return Record{}, ErrNotFound
}

func (r *MemoryRepository) List(_ context.Context, filter Filter) ([]Record, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]Record, 0)
	for _, record := range r.records {
		if filter.Chain != "" && record.Chain != filter.Chain {
			continue
		}
		if filter.Status != "" && record.Status != filter.Status {
			continue
		}
		result = append(result, cloneRecord(record))
	}
	sort.Slice(result, func(i, j int) bool { return result[i].CreatedAt.After(result[j].CreatedAt) })
	if filter.Limit > 0 && len(result) > filter.Limit {
		result = result[:filter.Limit]
	}
	return result, nil
}

func cloneRecord(record Record) Record {
	record.Nodes = append([]NodeRecord(nil), record.Nodes...)
	record.HeartbeatAt = time.Time{}
	return record
}

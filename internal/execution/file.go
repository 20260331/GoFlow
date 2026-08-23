package execution

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"sync"
)

type FileRepository struct {
	mu      sync.RWMutex
	path    string
	records map[string]Record
}

func OpenFile(path string) (*FileRepository, error) {
	repository := &FileRepository{path: path, records: make(map[string]Record)}
	content, err := os.ReadFile(path)
	if err == nil && len(content) > 0 {
		if err := json.Unmarshal(content, &repository.records); err != nil {
			return nil, err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	return repository, nil
}

func (r *FileRepository) persistLocked() error {
	content, err := json.MarshalIndent(r.records, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(r.path), 0o755); err != nil {
		return err
	}
	temporary := r.path + ".tmp"
	if err := os.WriteFile(temporary, content, 0o600); err != nil {
		return err
	}
	return os.Rename(temporary, r.path)
}

func (r *FileRepository) Create(_ context.Context, record Record) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.records[record.ID]; ok {
		return ErrIdempotencyClaim
	}
	if record.IdempotencyKey != "" {
		for _, item := range r.records {
			if item.Chain == record.Chain && item.IdempotencyKey == record.IdempotencyKey {
				return ErrIdempotencyClaim
			}
		}
	}
	r.records[record.ID] = cloneRecord(record)
	return r.persistLocked()
}

func (r *FileRepository) Get(_ context.Context, id string) (Record, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	item, ok := r.records[id]
	if !ok {
		return Record{}, ErrNotFound
	}
	return cloneRecord(item), nil
}

func (r *FileRepository) Update(_ context.Context, record Record) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.records[record.ID]; !ok {
		return ErrNotFound
	}
	record.Revision++
	r.records[record.ID] = cloneRecord(record)
	return r.persistLocked()
}

func (r *FileRepository) AppendNode(_ context.Context, id string, node NodeRecord) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	record, ok := r.records[id]
	if !ok {
		return ErrNotFound
	}
	record.Nodes = append(record.Nodes, node)
	record.Revision++
	r.records[id] = record
	return r.persistLocked()
}

func (r *FileRepository) FindByIdempotency(_ context.Context, chain, key string) (Record, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, item := range r.records {
		if item.Chain == chain && item.IdempotencyKey == key {
			return cloneRecord(item), nil
		}
	}
	return Record{}, ErrNotFound
}

func (r *FileRepository) List(_ context.Context, filter Filter) ([]Record, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]Record, 0)
	for _, item := range r.records {
		if filter.Chain != "" && item.Chain != filter.Chain {
			continue
		}
		if filter.Status != "" && item.Status != filter.Status {
			continue
		}
		result = append(result, cloneRecord(item))
	}
	sort.Slice(result, func(i, j int) bool { return result[i].CreatedAt.After(result[j].CreatedAt) })
	if filter.Limit > 0 && len(result) > filter.Limit {
		result = result[:filter.Limit]
	}
	return result, nil
}

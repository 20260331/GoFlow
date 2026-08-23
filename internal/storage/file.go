package storage

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"github.com/goflow/goflow/internal/versioning"
)

type fileState struct {
	Sets     map[string]versioning.RuleSet       `json:"sets"`
	Versions map[string][]versioning.RuleVersion `json:"versions"`
	NextID   int64                               `json:"next_id"`
}

type FileRepository struct {
	mu   sync.RWMutex
	path string
	data fileState
}

func OpenFile(path string) (*FileRepository, error) {
	store := &FileRepository{path: path, data: fileState{Sets: make(map[string]versioning.RuleSet), Versions: make(map[string][]versioning.RuleVersion), NextID: 1}}
	content, err := os.ReadFile(path)
	if err == nil && len(content) > 0 {
		if err := json.Unmarshal(content, &store.data); err != nil {
			return nil, err
		}
		if store.data.Sets == nil {
			store.data.Sets = make(map[string]versioning.RuleSet)
		}
		if store.data.Versions == nil {
			store.data.Versions = make(map[string][]versioning.RuleVersion)
		}
		if store.data.NextID <= 0 {
			store.data.NextID = 1
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	return store, nil
}

func (r *FileRepository) persistLocked() error {
	content, err := json.MarshalIndent(r.data, "", "  ")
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

func (r *FileRepository) CreateRuleSet(_ context.Context, name string) (versioning.RuleSet, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if set, ok := r.data.Sets[name]; ok {
		return set, nil
	}
	now := time.Now().UTC()
	set := versioning.RuleSet{ID: r.data.NextID, Name: name, Status: versioning.Draft, CreatedAt: now, UpdatedAt: now}
	r.data.NextID++
	r.data.Sets[name] = set
	return set, r.persistLocked()
}

func (r *FileRepository) GetRuleSet(_ context.Context, name string) (versioning.RuleSet, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	set, ok := r.data.Sets[name]
	if !ok {
		return versioning.RuleSet{}, versioning.ErrRuleSetNotFound
	}
	return set, nil
}

func (r *FileRepository) ListRuleSets(_ context.Context) ([]versioning.RuleSet, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]versioning.RuleSet, 0, len(r.data.Sets))
	for _, set := range r.data.Sets {
		result = append(result, set)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	return result, nil
}

func (r *FileRepository) CreateVersion(_ context.Context, version versioning.RuleVersion) (versioning.RuleVersion, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.data.Sets[version.RuleSetName]; !ok {
		return versioning.RuleVersion{}, versioning.ErrRuleSetNotFound
	}
	version.ID = r.data.NextID
	r.data.NextID++
	r.data.Versions[version.RuleSetName] = append(r.data.Versions[version.RuleSetName], version)
	return version, r.persistLocked()
}

func (r *FileRepository) GetVersion(_ context.Context, name string, number int) (versioning.RuleVersion, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, version := range r.data.Versions[name] {
		if version.Version == number {
			return snapshotVersion(version), nil
		}
	}
	return versioning.RuleVersion{}, versioning.ErrVersionNotFound
}

func (r *FileRepository) ListVersions(_ context.Context, name string) ([]versioning.RuleVersion, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]versioning.RuleVersion, 0, len(r.data.Versions[name]))
	for _, version := range r.data.Versions[name] {
		result = append(result, snapshotVersion(version))
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Version > result[j].Version })
	return result, nil
}

func snapshotVersion(version versioning.RuleVersion) versioning.RuleVersion {
	// Copy Content into a fresh backing array so callers cannot mutate the
	// bytes owned by the repository through the returned value. This keeps
	// GetVersion and ListVersions isolated from each other and from internal
	// storage, even across calls and repository reopenings. A nil/empty
	// Content stays nil/empty.
	version.Content = append([]byte(nil), version.Content...)
	return version
}

func (r *FileRepository) UpdateVersionStatus(_ context.Context, name string, number int, status versioning.Status) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for index := range r.data.Versions[name] {
		if r.data.Versions[name][index].Version == number {
			r.data.Versions[name][index].Status = status
			return r.persistLocked()
		}
	}
	return versioning.ErrVersionNotFound
}

func (r *FileRepository) SetCurrentVersion(_ context.Context, name string, number int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	set, ok := r.data.Sets[name]
	if !ok {
		return versioning.ErrRuleSetNotFound
	}
	set.CurrentVersion, set.Status, set.UpdatedAt = number, versioning.Published, time.Now().UTC()
	r.data.Sets[name] = set
	return r.persistLocked()
}

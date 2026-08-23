package versioning

import (
	"context"
	"sort"
	"sync"
)

type MemoryRepository struct {
	mu       sync.RWMutex
	sets     map[string]RuleSet
	versions map[string][]RuleVersion
	nextID   int64
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{sets: make(map[string]RuleSet), versions: make(map[string][]RuleVersion), nextID: 1}
}

func (r *MemoryRepository) CreateRuleSet(_ context.Context, name string) (RuleSet, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if existing, ok := r.sets[name]; ok {
		return existing, nil
	}
	now := timeNow()
	set := RuleSet{ID: r.nextID, Name: name, Status: Draft, CreatedAt: now, UpdatedAt: now}
	r.nextID++
	r.sets[name] = set
	return set, nil
}

func (r *MemoryRepository) GetRuleSet(_ context.Context, name string) (RuleSet, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	set, ok := r.sets[name]
	if !ok {
		return RuleSet{}, ErrRuleSetNotFound
	}
	return set, nil
}

func (r *MemoryRepository) ListRuleSets(_ context.Context) ([]RuleSet, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]RuleSet, 0, len(r.sets))
	for _, set := range r.sets {
		result = append(result, set)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	return result, nil
}

func (r *MemoryRepository) CreateVersion(_ context.Context, version RuleVersion) (RuleVersion, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.sets[version.RuleSetName]; !ok {
		return RuleVersion{}, ErrRuleSetNotFound
	}
	version.ID = r.nextID
	r.nextID++
	r.versions[version.RuleSetName] = append(r.versions[version.RuleSetName], version)
	return version, nil
}

func (r *MemoryRepository) GetVersion(_ context.Context, name string, number int) (RuleVersion, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, version := range r.versions[name] {
		if version.Version == number {
			return snapshotVersion(version), nil
		}
	}
	return RuleVersion{}, ErrVersionNotFound
}

func (r *MemoryRepository) ListVersions(_ context.Context, name string) ([]RuleVersion, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]RuleVersion, 0, len(r.versions[name]))
	for _, version := range r.versions[name] {
		result = append(result, snapshotVersion(version))
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Version > result[j].Version })
	return result, nil
}

func snapshotVersion(version RuleVersion) RuleVersion {
	// Copy Content into a fresh backing array so callers cannot mutate the
	// bytes owned by the repository through the returned value. This keeps
	// GetVersion and ListVersions isolated from each other and from internal
	// storage, even across calls. A nil/empty Content stays nil/empty.
	version.Content = append([]byte(nil), version.Content...)
	return version
}

func (r *MemoryRepository) UpdateVersionStatus(_ context.Context, name string, number int, status Status) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for index := range r.versions[name] {
		if r.versions[name][index].Version == number {
			r.versions[name][index].Status = status
			return nil
		}
	}
	return ErrVersionNotFound
}

func (r *MemoryRepository) SetCurrentVersion(_ context.Context, name string, number int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	set, ok := r.sets[name]
	if !ok {
		return ErrRuleSetNotFound
	}
	set.CurrentVersion, set.Status, set.UpdatedAt = number, Published, timeNow()
	r.sets[name] = set
	return nil
}

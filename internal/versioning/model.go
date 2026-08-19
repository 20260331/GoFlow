package versioning

import (
	"context"
	"errors"
	"time"
)

type Status string

const (
	Draft     Status = "draft"
	Validated Status = "validated"
	Published Status = "published"
	Archived  Status = "archived"
	Rejected  Status = "rejected"
)

var (
	ErrRuleSetNotFound   = errors.New("rule set not found")
	ErrVersionNotFound   = errors.New("rule version not found")
	ErrInvalidTransition = errors.New("invalid rule version transition")
)

type RuleSet struct {
	ID             int64
	Name           string
	CurrentVersion int
	Status         Status
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type RuleVersion struct {
	ID          int64
	RuleSetName string
	Version     int
	Content     []byte
	Checksum    string
	Status      Status
	Author      string
	ChangeNote  string
	CreatedAt   time.Time
	PublishedAt *time.Time
}

type Repository interface {
	CreateRuleSet(context.Context, string) (RuleSet, error)
	GetRuleSet(context.Context, string) (RuleSet, error)
	ListRuleSets(context.Context) ([]RuleSet, error)
	CreateVersion(context.Context, RuleVersion) (RuleVersion, error)
	GetVersion(context.Context, string, int) (RuleVersion, error)
	ListVersions(context.Context, string) ([]RuleVersion, error)
	UpdateVersionStatus(context.Context, string, int, Status) error
	SetCurrentVersion(context.Context, string, int) error
}

type Service struct {
	Repository Repository
	Validate   func([]byte) error
}

func (s *Service) Publish(ctx context.Context, name string, content []byte, author, note string) (RuleVersion, error) {
	if s.Validate != nil {
		if err := s.Validate(content); err != nil {
			return RuleVersion{}, err
		}
	}
	set, err := s.Repository.GetRuleSet(ctx, name)
	if err != nil {
		return RuleVersion{}, err
	}
	versions, err := s.Repository.ListVersions(ctx, name)
	if err != nil {
		return RuleVersion{}, err
	}
	next := 1
	if len(versions) > 0 {
		next = versions[0].Version + 1
	}
	now := time.Now().UTC()
	version, err := s.Repository.CreateVersion(ctx, RuleVersion{
		RuleSetName: name,
		Version:     next,
		Content:     append([]byte(nil), content...),
		Checksum:    checksum(content),
		Status:      Published,
		Author:      author,
		ChangeNote:  note,
		CreatedAt:   now,
		PublishedAt: &now,
	})
	if err != nil {
		return RuleVersion{}, err
	}
	if set.CurrentVersion > 0 {
		_ = s.Repository.UpdateVersionStatus(ctx, name, set.CurrentVersion, Archived)
	}
	if err := s.Repository.SetCurrentVersion(ctx, name, version.Version); err != nil {
		return RuleVersion{}, err
	}
	return version, nil
}

func (s *Service) Rollback(ctx context.Context, name string, version int) (RuleVersion, error) {
	target, err := s.Repository.GetVersion(ctx, name, version)
	if err != nil {
		return RuleVersion{}, err
	}
	if target.Status != Published && target.Status != Archived {
		return RuleVersion{}, ErrInvalidTransition
	}
	set, err := s.Repository.GetRuleSet(ctx, name)
	if err != nil {
		return RuleVersion{}, err
	}
	if set.CurrentVersion != version {
		_ = s.Repository.UpdateVersionStatus(ctx, name, set.CurrentVersion, Archived)
	}
	if err := s.Repository.UpdateVersionStatus(ctx, name, version, Published); err != nil {
		return RuleVersion{}, err
	}
	if err := s.Repository.SetCurrentVersion(ctx, name, version); err != nil {
		return RuleVersion{}, err
	}
	target.Status = Published
	return target, nil
}

func checksum(content []byte) string {
	// Kept in this package so every Repository exposes the same identity.
	return fmtChecksum(content)
}

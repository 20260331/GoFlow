package service

import (
	"context"

	"github.com/goflow/goflow/internal/versioning"
	"github.com/goflow/goflow/pkg/goflow"
)

type RuleService struct {
	Engine     *goflow.Engine
	Repository versioning.Repository
}

func (s *RuleService) Ensure(ctx context.Context, name string) (versioning.RuleSet, error) {
	set, err := s.Repository.GetRuleSet(ctx, name)
	if err == nil {
		return set, nil
	}
	return s.Repository.CreateRuleSet(ctx, name)
}

func (s *RuleService) Validate(ctx context.Context, content []byte) error {
	return s.Engine.Validate(ctx, content)
}

func (s *RuleService) Publish(ctx context.Context, name string, content []byte, author, note string) (versioning.RuleVersion, error) {
	if _, err := s.Ensure(ctx, name); err != nil {
		return versioning.RuleVersion{}, err
	}
	service := versioning.Service{Repository: s.Repository, Validate: func(content []byte) error { return s.Engine.Validate(ctx, content) }}
	version, err := service.Publish(ctx, name, content, author, note)
	if err != nil {
		return versioning.RuleVersion{}, err
	}
	if err := s.Engine.Reload(ctx, content); err != nil {
		return versioning.RuleVersion{}, err
	}
	return version, nil
}

func (s *RuleService) Rollback(ctx context.Context, name string, number int) (versioning.RuleVersion, error) {
	service := versioning.Service{Repository: s.Repository}
	version, err := service.Rollback(ctx, name, number)
	if err != nil {
		return versioning.RuleVersion{}, err
	}
	if err := s.Engine.Reload(ctx, version.Content); err != nil {
		return versioning.RuleVersion{}, err
	}
	return version, nil
}

func (s *RuleService) Versions(ctx context.Context, name string) ([]versioning.RuleVersion, error) {
	return s.Repository.ListVersions(ctx, name)
}
func (s *RuleService) Current(ctx context.Context, name string) (versioning.RuleVersion, error) {
	set, err := s.Repository.GetRuleSet(ctx, name)
	if err != nil {
		return versioning.RuleVersion{}, err
	}
	return s.Repository.GetVersion(ctx, name, set.CurrentVersion)
}

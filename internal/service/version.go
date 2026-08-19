package service

import (
	"context"
	"fmt"

	"github.com/goflow/goflow/internal/versioning"
)

func (s *RuleService) Summary(ctx context.Context, name string) (string, error) {
	version, err := s.Current(ctx, name)
	if err != nil {
		return "", err
	}
	return versioning.Summarize(version), nil
}

func (s *RuleService) RequireVersion(ctx context.Context, name string, expected int) error {
	set, err := s.Repository.GetRuleSet(ctx, name)
	if err != nil {
		return err
	}
	if set.CurrentVersion != expected {
		return fmt.Errorf("rule %s version is %d, want %d", name, set.CurrentVersion, expected)
	}
	return nil
}

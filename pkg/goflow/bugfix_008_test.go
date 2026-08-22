package goflow_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/goflow/goflow/pkg/goflow"
)

func TestRuleVersionContentIsolatedFromMemoryRepository(t *testing.T) {
	repository := goflow.NewMemoryRuleRepository()
	assertRuleVersionContentIsolation(t, repository)
}

func TestRuleVersionContentIsolatedFromFileRepository(t *testing.T) {
	repository, err := goflow.OpenRuleFile(filepath.Join(t.TempDir(), "rules.json"))
	if err != nil {
		t.Fatal(err)
	}
	assertRuleVersionContentIsolation(t, repository)
}

func assertRuleVersionContentIsolation(t *testing.T, repository goflow.RuleRepository) {
	t.Helper()
	ctx := context.Background()
	if _, err := repository.CreateRuleSet(ctx, "payments"); err != nil {
		t.Fatal(err)
	}
	created, err := repository.CreateVersion(ctx, goflow.RuleVersion{
		RuleSetName: "payments",
		Version:     1,
		Content:     []byte("amount > 0"),
	})
	if err != nil {
		t.Fatal(err)
	}

	fetched, err := repository.GetVersion(ctx, "payments", created.Version)
	if err != nil {
		t.Fatal(err)
	}
	fetched.Content[0] = 'X'

	listed, err := repository.ListVersions(ctx, "payments")
	if err != nil {
		t.Fatal(err)
	}
	listed[0].Content[1] = 'Y'

	stored, err := repository.GetVersion(ctx, "payments", created.Version)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(stored.Content), "amount > 0"; got != want {
		t.Fatalf("repository content changed through returned value: got %q, want %q", got, want)
	}
}

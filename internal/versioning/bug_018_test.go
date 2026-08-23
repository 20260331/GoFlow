package versioning_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/goflow/goflow/internal/storage"
	"github.com/goflow/goflow/internal/versioning"
)

func TestBug018_CanceledContextStopsVersionRepositoryReads(t *testing.T) {
	tests := []struct {
		name string
		open func(t *testing.T) versioning.Repository
	}{
		{
			name: "memory",
			open: func(t *testing.T) versioning.Repository {
				return versioning.NewMemoryRepository()
			},
		},
		{
			name: "file",
			open: func(t *testing.T) versioning.Repository {
				repository, err := storage.OpenFile(filepath.Join(t.TempDir(), "rules.json"))
				if err != nil {
					t.Fatal(err)
				}
				return repository
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := test.open(t)
			seedVersion(t, repository)
			ctx, cancel := context.WithCancel(context.Background())
			cancel()

			if _, err := repository.GetVersion(ctx, "orders", 1); !errors.Is(err, context.Canceled) {
				t.Errorf("GetVersion error = %v, want context.Canceled", err)
			}
			if _, err := repository.ListVersions(ctx, "orders"); !errors.Is(err, context.Canceled) {
				t.Errorf("ListVersions error = %v, want context.Canceled", err)
			}
		})
	}
}

func seedVersion(t *testing.T, repository versioning.Repository) {
	t.Helper()
	ctx := context.Background()
	if _, err := repository.CreateRuleSet(ctx, "orders"); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.CreateVersion(ctx, versioning.RuleVersion{
		RuleSetName: "orders",
		Version:     1,
		Content:     []byte("chain orders { validate }"),
		Status:      versioning.Published,
	}); err != nil {
		t.Fatal(err)
	}
}

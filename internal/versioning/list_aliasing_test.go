package versioning_test

import (
	"context"
	"testing"

	"github.com/goflow/goflow/internal/storage"
	"github.com/goflow/goflow/internal/versioning"
)

func TestListVersionsReturnsIndependentSnapshot(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		new  func(t *testing.T) versioning.Repository
	}{
		{
			name: "memory",
			new: func(t *testing.T) versioning.Repository {
				t.Helper()
				return versioning.NewMemoryRepository()
			},
		},
		{
			name: "file",
			new: func(t *testing.T) versioning.Repository {
				t.Helper()
				repository, err := storage.OpenFile(t.TempDir() + "/rules.json")
				if err != nil {
					t.Fatal(err)
				}
				return repository
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := test.new(t)
			ctx := context.Background()
			if _, err := repository.CreateRuleSet(ctx, "orders"); err != nil {
				t.Fatal(err)
			}
			for _, number := range []int{1, 2} {
				if _, err := repository.CreateVersion(ctx, versioning.RuleVersion{
					RuleSetName: "orders",
					Version:     number,
					Content:     []byte("chain orders { finish }"),
					Checksum:    "checksum",
					Status:      versioning.Published,
				}); err != nil {
					t.Fatal(err)
				}
			}

			listed, err := repository.ListVersions(ctx, "orders")
			if err != nil {
				t.Fatal(err)
			}
			listed[0].Version = 99
			listed[0].Status = versioning.Archived

			again, err := repository.ListVersions(ctx, "orders")
			if err != nil {
				t.Fatal(err)
			}
			if again[0].Version != 2 || again[0].Status != versioning.Published {
				t.Fatalf("ListVersions exposed repository state: got version=%d status=%q, want version=2 status=%q", again[0].Version, again[0].Status, versioning.Published)
			}
			if _, err := repository.GetVersion(ctx, "orders", 2); err != nil {
				t.Fatalf("version 2 disappeared after caller changed list result: %v", err)
			}
		})
	}
}

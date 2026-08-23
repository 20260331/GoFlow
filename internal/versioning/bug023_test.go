package versioning_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/goflow/goflow/internal/storage"
	"github.com/goflow/goflow/internal/versioning"
)

func TestBug023_PublishAllocatesNextVersionFromLatest(t *testing.T) {
	tests := []struct {
		name string
		open func(*testing.T) versioning.Repository
	}{
		{
			name: "memory",
			open: func(*testing.T) versioning.Repository {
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
			ctx := context.Background()
			repository := test.open(t)
			if _, err := repository.CreateRuleSet(ctx, "orders"); err != nil {
				t.Fatal(err)
			}
			service := versioning.Service{Repository: repository}
			for want, content := range [][]byte{[]byte("first"), []byte("second"), []byte("third")} {
				version, err := service.Publish(ctx, "orders", content, "author", "update")
				if err != nil {
					t.Fatal(err)
				}
				if version.Version != want+1 {
					t.Fatalf("publish %d created version %d, want %d", want+1, version.Version, want+1)
				}
			}

			versions, err := repository.ListVersions(ctx, "orders")
			if err != nil {
				t.Fatal(err)
			}
			if len(versions) != 3 || versions[0].Version != 3 || versions[1].Version != 2 || versions[2].Version != 1 {
				t.Fatalf("versions = %#v, want latest-first [3 2 1]", versions)
			}
			set, err := repository.GetRuleSet(ctx, "orders")
			if err != nil {
				t.Fatal(err)
			}
			if set.CurrentVersion != 3 {
				t.Fatalf("current version = %d, want 3", set.CurrentVersion)
			}
		})
	}
}

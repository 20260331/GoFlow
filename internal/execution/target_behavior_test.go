package execution

import (
	"context"
	"testing"
)

func TestTargetBehavior(t *testing.T) {
	tests := []struct {
		name string
		open func(t *testing.T) Repository
	}{
		{
			name: "memory",
			open: func(t *testing.T) Repository { return NewMemoryRepository() },
		},
		{
			name: "file",
			open: func(t *testing.T) Repository {
				repository, err := OpenFile(t.TempDir() + "/executions.json")
				if err != nil {
					t.Fatal(err)
				}
				return repository
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Run("get", func(t *testing.T) {
				repository := test.open(t)
				createRecord(t, repository)
				got, err := repository.Get(context.Background(), "execution-1")
				if err != nil {
					t.Fatal(err)
				}
				got.Nodes[0].Node = "tampered"
				assertOriginal(t, repository)
			})

			t.Run("list", func(t *testing.T) {
				repository := test.open(t)
				createRecord(t, repository)
				listed, err := repository.List(context.Background(), Filter{Chain: "flow"})
				if err != nil {
					t.Fatal(err)
				}
				if len(listed) != 1 {
					t.Fatalf("listed records = %d, want 1", len(listed))
				}
				listed[0].Nodes[0].Node = "tampered"
				assertOriginal(t, repository)
			})
		})
	}
}

func createRecord(t *testing.T, repository Repository) {
	t.Helper()
	record := Record{
		ID:    "execution-1",
		Chain: "flow",
		Nodes: []NodeRecord{{Node: "validate", Status: Succeeded}},
	}
	if err := repository.Create(context.Background(), record); err != nil {
		t.Fatal(err)
	}
}

func assertOriginal(t *testing.T, repository Repository) {
	t.Helper()
	record, err := repository.Get(context.Background(), "execution-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(record.Nodes) != 1 || record.Nodes[0].Node != "validate" {
		t.Fatalf("stored nodes = %#v, want validate node", record.Nodes)
	}
}

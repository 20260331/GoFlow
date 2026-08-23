package execution

import (
	"context"
	"testing"
)

func TestExecutionRecordPayloadsAreIsolated(t *testing.T) {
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
			repository := test.open(t)
			createPayloadRecord(t, repository)

			got, err := repository.Get(context.Background(), "execution-011")
			if err != nil {
				t.Fatal(err)
			}
			got.Input.(map[string]any)["tenant"] = "tampered-get"
			got.Output.(map[string]any)["count"] = 99
			assertOriginalPayload(t, repository)

			listed, err := repository.List(context.Background(), Filter{Chain: "payload-flow"})
			if err != nil {
				t.Fatal(err)
			}
			if len(listed) != 1 {
				t.Fatalf("listed records = %d, want 1", len(listed))
			}
			listed[0].Input.(map[string]any)["tenant"] = "tampered-list"
			listed[0].Output.(map[string]any)["count"] = 100
			assertOriginalPayload(t, repository)
		})
	}
}

func createPayloadRecord(t *testing.T, repository Repository) {
	t.Helper()
	record := Record{
		ID:     "execution-011",
		Chain:  "payload-flow",
		Input:  map[string]any{"tenant": "acme"},
		Output: map[string]any{"count": 7},
	}
	if err := repository.Create(context.Background(), record); err != nil {
		t.Fatal(err)
	}
}

func assertOriginalPayload(t *testing.T, repository Repository) {
	t.Helper()
	record, err := repository.Get(context.Background(), "execution-011")
	if err != nil {
		t.Fatal(err)
	}
	input := record.Input.(map[string]any)
	output := record.Output.(map[string]any)
	if input["tenant"] != "acme" || output["count"] != 7 {
		t.Fatalf("stored payload = input %#v output %#v, want original values", input, output)
	}
}

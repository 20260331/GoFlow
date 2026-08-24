package recovery

import (
	"context"
	"testing"
	"time"

	"github.com/goflow/goflow/internal/execution"
)

type transitionRepository struct {
	record         execution.Record
	beforeFirstGet func()
	updated        bool
}

func (r *transitionRepository) Create(context.Context, execution.Record) error { return nil }
func (r *transitionRepository) Get(context.Context, string) (execution.Record, error) {
	if r.beforeFirstGet != nil {
		r.beforeFirstGet()
		r.beforeFirstGet = nil
	}
	return r.record, nil
}
func (r *transitionRepository) Update(_ context.Context, record execution.Record) error {
	r.updated = true
	r.record = record
	return nil
}
func (r *transitionRepository) AppendNode(context.Context, string, execution.NodeRecord) error {
	return nil
}
func (r *transitionRepository) FindByIdempotency(context.Context, string, string) (execution.Record, error) {
	return execution.Record{}, execution.ErrNotFound
}
func (r *transitionRepository) List(context.Context, execution.Filter) ([]execution.Record, error) {
	return []execution.Record{r.record}, nil
}

func TestBug027_RecoveryDoesNotPauseExecutionThatFinishedAfterScan(t *testing.T) {
	now := time.Now().UTC()
	repository := &transitionRepository{record: execution.Record{
		ID:          "execution-1",
		Status:      execution.Running,
		HeartbeatAt: now.Add(-time.Hour),
	}}
	repository.beforeFirstGet = func() {
		repository.record.Status = execution.Succeeded
		repository.record.HeartbeatAt = now
	}

	scanner := Scanner{Repository: repository, StaleAfter: time.Minute}
	if _, err := scanner.PauseStale(context.Background()); err != nil {
		t.Fatal(err)
	}
	if repository.record.Status != execution.Succeeded {
		t.Fatalf("status = %q, want succeeded", repository.record.Status)
	}
	if repository.updated {
		t.Fatal("stale recovery scan overwrote a terminal execution")
	}
}

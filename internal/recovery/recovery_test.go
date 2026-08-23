package recovery

import (
	"context"
	"testing"
	"time"

	"github.com/goflow/goflow/internal/execution"
)

func TestScannerUsesReturnedHeartbeatForRunningRecords(t *testing.T) {
	ctx := context.Background()
	repository := execution.NewMemoryRepository()
	now := time.Now().UTC()
	for _, record := range []execution.Record{
		{
			ID:          "recent-heartbeat",
			Chain:       "flow",
			Status:      execution.Running,
			CreatedAt:   now.Add(-time.Hour),
			HeartbeatAt: now.Add(-time.Minute),
		},
		{
			ID:          "stale-heartbeat",
			Chain:       "flow",
			Status:      execution.Running,
			CreatedAt:   now.Add(-time.Hour),
			HeartbeatAt: now.Add(-time.Hour),
		},
	} {
		if err := repository.Create(ctx, record); err != nil {
			t.Fatal(err)
		}
	}

	records, err := (Scanner{Repository: repository, StaleAfter: 10 * time.Minute}).Scan(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].ID != "stale-heartbeat" {
		t.Fatalf("stale records = %#v, want only stale-heartbeat", records)
	}
}

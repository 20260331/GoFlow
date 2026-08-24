package runtime

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/goflow/goflow/internal/core"
	"github.com/goflow/goflow/internal/events"
	"github.com/goflow/goflow/internal/execution"
)

type bug030FinishNode struct{}

func (bug030FinishNode) Name() string { return "finish" }

func (bug030FinishNode) Execute(_ context.Context, exec *core.ExecutionContext) error {
	exec.SetOutput("finish", "ok")
	return nil
}

func TestBug030_FinishedEventCanUnsubscribeAfterTerminalRecordIsPersisted(t *testing.T) {
	registry := core.NewRegistry()
	if err := registry.Register("finish", func() core.Node { return bug030FinishNode{} }); err != nil {
		t.Fatal(err)
	}
	repository := execution.NewMemoryRepository()
	bus := events.NewBus()
	engine, err := New(Config{
		Registry:            registry,
		Rules:               []byte(`chain flow { finish }`),
		ExecutionRepository: repository,
		EventBus:            bus,
	})
	if err != nil {
		t.Fatal(err)
	}

	observed := make(chan execution.Record, 1)
	observerErr := make(chan error, 1)
	var unsubscribe func()
	unsubscribe = bus.Subscribe(func(event events.Event) {
		if event.Type != events.ExecutionFinished {
			return
		}
		record, err := engine.GetExecution(context.Background(), event.ExecutionID)
		if err != nil {
			observerErr <- fmt.Errorf("GetExecution from finished handler: %w", err)
			return
		}
		observed <- record
		unsubscribe()
	})

	completed := make(chan error, 1)
	go func() {
		_, err := engine.Execute(context.Background(), "flow", nil)
		completed <- err
	}()

	select {
	case err := <-completed:
		if err != nil {
			t.Fatalf("Execute() error = %v", err)
		}
	case <-time.After(250 * time.Millisecond):
		t.Fatal("execution did not return after a finished-event handler unsubscribed")
	}

	select {
	case err := <-observerErr:
		t.Fatal(err)
	case record := <-observed:
		if record.Status != execution.Succeeded {
			t.Errorf("finished event observed status %q, want %q", record.Status, execution.Succeeded)
		}
		if record.Output != "ok" {
			t.Errorf("finished event observed output %#v, want %q", record.Output, "ok")
		}
		if len(record.Nodes) != 1 || record.Nodes[0].Status != execution.Succeeded {
			t.Errorf("finished event observed nodes %#v, want one succeeded node", record.Nodes)
		}
	default:
		t.Fatal("finished event was not observed")
	}
}

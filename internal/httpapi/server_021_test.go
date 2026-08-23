package httpapi

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/goflow/goflow/internal/execution"
	"github.com/goflow/goflow/internal/service"
	"github.com/goflow/goflow/pkg/goflow"
)

type requestLifetimeNode struct {
	started  chan<- struct{}
	canceled chan<- struct{}
	release  <-chan struct{}
}

func (requestLifetimeNode) Name() string { return "wait" }

func (n requestLifetimeNode) Execute(ctx context.Context, _ *goflow.ExecutionContext) error {
	close(n.started)
	select {
	case <-n.release:
		return nil
	case <-ctx.Done():
		close(n.canceled)
		return ctx.Err()
	}
}

func TestBug021_RequestCancellationDoesNotCancelAcceptedExecution(t *testing.T) {
	started := make(chan struct{})
	canceled := make(chan struct{})
	release := make(chan struct{})
	registry := goflow.NewRegistry()
	if err := registry.Register("wait", func() goflow.Node {
		return requestLifetimeNode{started: started, canceled: canceled, release: release}
	}); err != nil {
		t.Fatal(err)
	}
	store := goflow.NewMemoryExecutionRepository()
	engine, err := goflow.New(goflow.Config{
		Registry:            registry,
		Rules:               []byte(`chain flow { wait }`),
		ExecutionRepository: store,
	})
	if err != nil {
		t.Fatal(err)
	}
	server := &Server{Execution: service.NewExecutionService(engine)}
	requestContext, cancelRequest := context.WithCancel(context.Background())
	request := httptest.NewRequest(http.MethodPost, "/api/v1/executions", bytes.NewBufferString(`{"chain":"flow"}`)).WithContext(requestContext)
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusAccepted {
		t.Fatalf("start status = %d body=%s", response.Code, response.Body.String())
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("execution did not start")
	}
	cancelRequest()
	select {
	case <-canceled:
		t.Fatal("accepted execution inherited request cancellation")
	case <-time.After(30 * time.Millisecond):
	}
	close(release)

	deadline := time.Now().Add(time.Second)
	for {
		records, err := store.List(context.Background(), execution.Filter{})
		if err != nil {
			t.Fatal(err)
		}
		if len(records) == 1 && records[0].Status != execution.Running && records[0].Status != execution.Created {
			if records[0].Status != execution.Succeeded {
				t.Fatalf("execution status = %s, want %s", records[0].Status, execution.Succeeded)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("accepted execution did not complete")
		}
		time.Sleep(time.Millisecond)
	}
}

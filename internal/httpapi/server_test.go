package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/goflow/goflow/internal/execution"
	"github.com/goflow/goflow/internal/service"
	"github.com/goflow/goflow/pkg/goflow"
)

type apiNode struct{}

func (apiNode) Name() string { return "finish" }
func (apiNode) Execute(_ context.Context, exec *goflow.ExecutionContext) error {
	exec.SetOutput("finish", "ok")
	return nil
}

func TestExecutionEndpoints(t *testing.T) {
	registry := goflow.NewRegistry()
	if err := registry.Register("finish", func() goflow.Node { return apiNode{} }); err != nil {
		t.Fatal(err)
	}
	store := goflow.NewMemoryExecutionRepository()
	engine, err := goflow.New(goflow.Config{Registry: registry, Rules: []byte(`chain flow { finish }`), ExecutionRepository: store})
	if err != nil {
		t.Fatal(err)
	}
	server := &Server{Execution: service.NewExecutionService(engine)}
	handler := server.Handler()
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/v1/executions", bytes.NewBufferString(`{"chain":"flow","input":{}}`))
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusAccepted {
		t.Fatalf("status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	var started map[string]string
	if err := json.Unmarshal(recorder.Body.Bytes(), &started); err != nil {
		t.Fatal(err)
	}
	id := started["execution_id"]
	deadline := time.Now().Add(time.Second)
	for {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/executions/"+id, nil))
		if response.Code == http.StatusOK {
			var record execution.Record
			if err := json.Unmarshal(response.Body.Bytes(), &record); err != nil {
				t.Fatal(err)
			}
			if record.Status == execution.Created || record.Status == execution.Running {
				if time.Now().After(deadline) {
					t.Fatalf("execution did not finish: %s", response.Body.String())
				}
				time.Sleep(5 * time.Millisecond)
				continue
			}
			if record.Status != execution.Succeeded {
				t.Fatalf("status = %s", record.Status)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("execution did not finish: %s", response.Body.String())
		}
		time.Sleep(5 * time.Millisecond)
	}
	traceResponse := httptest.NewRecorder()
	handler.ServeHTTP(traceResponse, httptest.NewRequest(http.MethodGet, "/api/v1/executions/"+id+"/trace", nil))
	if traceResponse.Code != http.StatusOK {
		t.Fatalf("trace status = %d", traceResponse.Code)
	}
}

package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goflow/goflow/internal/service"
	"github.com/goflow/goflow/pkg/goflow"
)

func TestBug020_ReadinessTracksClosedEngine(t *testing.T) {
	engine, err := goflow.New(goflow.Config{})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if err := engine.Close(context.Background()); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	executionService := service.NewExecutionService(engine)
	health := executionService.Health(context.Background())
	if health.Ready {
		t.Errorf("Health after Close = ready with details %#v, want not ready", health.Details)
	}
	if got := health.Details["engine"]; got != "closed" {
		t.Errorf("Health engine detail = %q, want closed", got)
	}

	handler := (&Server{Execution: executionService}).Handler()
	ready := httptest.NewRecorder()
	handler.ServeHTTP(ready, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if ready.Code != http.StatusServiceUnavailable {
		t.Errorf("GET /readyz after Close status = %d, want %d; body=%s", ready.Code, http.StatusServiceUnavailable, ready.Body.String())
	}

	live := httptest.NewRecorder()
	handler.ServeHTTP(live, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if live.Code != http.StatusOK {
		t.Errorf("GET /healthz after Close status = %d, want %d", live.Code, http.StatusOK)
	}
}

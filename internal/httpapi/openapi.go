package httpapi

import (
	"net/http"

	"github.com/goflow/goflow/internal/transport"
)

type Operation struct {
	Method  string `json:"method"`
	Path    string `json:"path"`
	Summary string `json:"summary"`
}

func Operations() []Operation {
	return []Operation{
		{Method: http.MethodPost, Path: "/api/v1/executions", Summary: "start an execution"},
		{Method: http.MethodGet, Path: "/api/v1/executions/{id}", Summary: "get an execution"},
		{Method: http.MethodPost, Path: "/api/v1/executions/{id}/cancel", Summary: "cancel an execution"},
		{Method: http.MethodGet, Path: "/api/v1/executions/{id}/trace", Summary: "get execution trace"},
		{Method: http.MethodPost, Path: "/api/v1/rules/{name}/validate", Summary: "validate rules"},
		{Method: http.MethodPost, Path: "/api/v1/rules/{name}/publish", Summary: "publish a rule version"},
		{Method: http.MethodPost, Path: "/api/v1/rules/{name}/rollback", Summary: "rollback a rule version"},
		{Method: http.MethodGet, Path: "/api/v1/rules/{name}/versions", Summary: "list rule versions"},
		{Method: http.MethodGet, Path: "/healthz", Summary: "liveness probe"},
		{Method: http.MethodGet, Path: "/readyz", Summary: "readiness probe"},
		{Method: http.MethodGet, Path: "/metrics", Summary: "metrics endpoint"},
	}
}

func OpenAPIHandler(w http.ResponseWriter, _ *http.Request) {
	transport.JSON(w, http.StatusOK, map[string]any{"openapi": "3.0.0", "info": map[string]string{"title": "GoFlow API", "version": "v1"}, "operations": Operations()})
}

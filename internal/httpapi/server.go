package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/goflow/goflow/internal/api"
	"github.com/goflow/goflow/internal/diagnostics"
	"github.com/goflow/goflow/internal/execution"
	"github.com/goflow/goflow/internal/metrics"
	"github.com/goflow/goflow/internal/service"
	"github.com/goflow/goflow/internal/transport"
)

type Server struct {
	Execution *service.ExecutionService
	Rules     RuleHandler
	Rule      *service.RuleService
	Metrics   *metrics.Registry
}

type RuleHandler interface {
	Validate(context.Context, []byte) error
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		transport.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, _ *http.Request) {
		if s.Execution == nil || s.Execution.Engine == nil {
			transport.Error(w, http.StatusServiceUnavailable, "not_ready", errors.New("execution service is unavailable"))
			return
		}
		transport.JSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})
	mux.HandleFunc("/api/v1/executions", s.executions)
	mux.HandleFunc("/api/v1/executions/", s.executionByID)
	mux.HandleFunc("/api/v1/rules/", s.rules)
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		if s.Metrics == nil {
			transport.Error(w, http.StatusNotImplemented, "metrics_unavailable", errors.New("metrics are not configured"))
			return
		}
		s.Metrics.ServeHTTP(w, r)
	})
	mux.HandleFunc("/diagnostics", func(w http.ResponseWriter, _ *http.Request) { transport.JSON(w, http.StatusOK, diagnostics.Capture()) })
	return mux
}

func (s *Server) executions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		transport.Error(w, http.StatusMethodNotAllowed, "method_not_allowed", errors.New("POST required"))
		return
	}
	var request api.StartExecutionRequest
	if err := transport.Decode(r, &request); err != nil {
		transport.Error(w, http.StatusBadRequest, "invalid_json", err)
		return
	}
	if request.Chain == "" {
		transport.Error(w, http.StatusBadRequest, "invalid_chain", errors.New("chain is required"))
		return
	}
	executionContext := r.Context()
	id, err := s.Execution.Start(executionContext, request.Chain, request.Input, request.IdempotencyKey)
	if err != nil {
		transport.Error(w, http.StatusInternalServerError, "start_failed", err)
		return
	}
	transport.JSON(w, http.StatusAccepted, api.StartExecutionResponse{ExecutionID: id, Status: string(execution.Created)})
}

func (s *Server) rules(w http.ResponseWriter, r *http.Request) {
	if s.Rule == nil {
		transport.Error(w, http.StatusNotImplemented, "rules_unavailable", errors.New("rule service is not configured"))
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/rules/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) < 2 {
		transport.Error(w, http.StatusBadRequest, "invalid_rule_path", errors.New("rule name and operation are required"))
		return
	}
	name, operation := parts[0], parts[1]
	switch operation {
	case "validate":
		var request api.RuleValidateRequest
		if err := transport.Decode(r, &request); err != nil {
			transport.Error(w, http.StatusBadRequest, "invalid_json", err)
			return
		}
		err := s.Rule.Validate(r.Context(), []byte(request.Content))
		if err != nil {
			transport.Error(w, http.StatusBadRequest, "invalid_rule", err)
			return
		}
		transport.JSON(w, http.StatusOK, map[string]string{"status": "valid"})
	case "publish":
		var request api.RulePublishRequest
		if err := transport.Decode(r, &request); err != nil {
			transport.Error(w, http.StatusBadRequest, "invalid_json", err)
			return
		}
		version, err := s.Rule.Publish(r.Context(), name, []byte(request.Content), request.Author, request.ChangeNote)
		if err != nil {
			transport.Error(w, http.StatusBadRequest, "publish_failed", err)
			return
		}
		transport.JSON(w, http.StatusCreated, version)
	case "rollback":
		var request struct {
			Version int `json:"version"`
		}
		if err := transport.Decode(r, &request); err != nil {
			transport.Error(w, http.StatusBadRequest, "invalid_json", err)
			return
		}
		version, err := s.Rule.Rollback(r.Context(), name, request.Version)
		if err != nil {
			transport.Error(w, http.StatusBadRequest, "rollback_failed", err)
			return
		}
		transport.JSON(w, http.StatusOK, version)
	case "versions":
		versions, err := s.Rule.Versions(r.Context(), name)
		if err != nil {
			transport.Error(w, http.StatusNotFound, "versions_failed", err)
			return
		}
		transport.JSON(w, http.StatusOK, versions)
	default:
		transport.Error(w, http.StatusNotFound, "unknown_rule_operation", errors.New("unknown rule operation"))
	}
}

func (s *Server) executionByID(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/executions/")
	if id == "" {
		transport.Error(w, http.StatusBadRequest, "invalid_id", errors.New("execution id is required"))
		return
	}
	if r.Method == http.MethodGet && strings.HasSuffix(id, "/trace") {
		id = strings.TrimSuffix(id, "/trace")
		record, err := s.Execution.Get(r.Context(), id)
		if err != nil {
			transport.Error(w, http.StatusNotFound, "not_found", err)
			return
		}
		transport.JSON(w, http.StatusOK, record.Nodes)
		return
	}
	if r.Method == http.MethodPost && strings.HasSuffix(id, "/cancel") {
		id = strings.TrimSuffix(id, "/cancel")
		if err := s.Execution.Cancel(id); err != nil {
			status := http.StatusNotFound
			if !errors.Is(err, execution.ErrNotFound) {
				status = http.StatusInternalServerError
			}
			transport.Error(w, status, "cancel_failed", err)
			return
		}
		transport.JSON(w, http.StatusAccepted, map[string]string{"status": "cancel_requested"})
		return
	}
	if r.Method != http.MethodGet {
		transport.Error(w, http.StatusMethodNotAllowed, "method_not_allowed", errors.New("GET required"))
		return
	}
	record, err := s.Execution.Get(r.Context(), id)
	if err != nil {
		transport.Error(w, http.StatusNotFound, "not_found", err)
		return
	}
	transport.JSON(w, http.StatusOK, record)
}

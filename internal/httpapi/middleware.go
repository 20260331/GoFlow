package httpapi

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/goflow/goflow/internal/transport"
)

func Middleware(next http.Handler, logger *slog.Logger) http.Handler {
	return transport.RequestIDMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		next.ServeHTTP(w, r)
		if logger != nil {
			logger.Info("http request", "method", r.Method, "path", r.URL.Path, "duration", time.Since(started), "request_id", transport.RequestID(r.Context()))
		}
	}))
}

func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recover() != nil {
				transport.Error(w, http.StatusInternalServerError, "panic", errPanic)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

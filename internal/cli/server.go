package cli

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/goflow/goflow/internal/httpapi"
	"github.com/goflow/goflow/internal/logging"
	"github.com/goflow/goflow/internal/service"
	"github.com/goflow/goflow/pkg/goflow"
)

func Serve(ctx context.Context, engine *goflow.Engine, address string) error {
	if address == "" {
		address = ":8080"
	}
	server := &http.Server{Addr: address, Handler: httpapi.Recover(httpapi.Middleware((&httpapi.Server{Execution: service.NewExecutionService(engine)}).Handler(), logging.New(0))), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		shutdownContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownContext)
	}()
	err := server.ListenAndServe()
	if err == http.ErrServerClosed {
		return nil
	}
	return fmt.Errorf("serve: %w", err)
}

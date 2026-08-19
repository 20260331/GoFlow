package middleware

import (
	"context"

	"github.com/goflow/goflow/internal/core"
)

type Handler func(context.Context, *core.ExecutionContext) error

type Middleware func(string, Handler) Handler

func Chain(name string, terminal Handler, middlewares ...Middleware) Handler {
	result := terminal
	for index := len(middlewares) - 1; index >= 0; index-- {
		result = middlewares[index](name, result)
	}
	return result
}

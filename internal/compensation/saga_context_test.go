package compensation

import (
	"context"
	"errors"
	"testing"
)

type rollbackContextKey struct{}

func TestBug028_CompensationKeepsValuesAfterExecutionCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.WithValue(context.Background(), rollbackContextKey{}, "request-028"))
	defer cancel()

	var compensationRan bool
	saga := New()
	if err := saga.Add(Step{
		Name:    "reserve",
		Execute: func(context.Context) error { return nil },
		Compensate: func(rollbackCtx context.Context) error {
			if got, want := rollbackCtx.Value(rollbackContextKey{}), "request-028"; got != want {
				return errors.New("rollback lost request value")
			}
			if err := rollbackCtx.Err(); err != nil {
				return err
			}
			compensationRan = true
			return nil
		},
	}); err != nil {
		t.Fatal(err)
	}
	if err := saga.Add(Step{
		Name: "charge",
		Execute: func(context.Context) error {
			cancel()
			return context.Canceled
		},
	}); err != nil {
		t.Fatal(err)
	}

	result, err := saga.Run(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Run error = %v, want context cancellation", err)
	}
	if !compensationRan {
		t.Fatal("compensation did not run with a usable request context")
	}
	if len(result.CompensationErrors) != 0 {
		t.Fatalf("compensation errors = %v", result.CompensationErrors)
	}
	if len(result.Compensated) != 1 || result.Compensated[0] != "reserve" {
		t.Fatalf("compensated = %v, want [reserve]", result.Compensated)
	}
}

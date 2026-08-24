package compensation

import "context"

func compensate(ctx context.Context, steps []Step, result Result) {
	// The rollback context must still carry the request's values (audit data,
	// tracing, etc.) but must not be terminated by a cancellation that already
	// fired during the failed step. WithoutCancel keeps the parent's values
	// while stripping its cancellation signal.
	rollbackCtx := context.WithoutCancel(ctx)
	for index := len(result.Completed) - 1; index >= 0; index-- {
		name := result.Completed[index]
		for _, step := range steps {
			if step.Name != name || step.Compensate == nil {
				continue
			}
			if err := step.Compensate(rollbackCtx); err != nil {
				result.CompensationErrors[name] = err
			} else {
				result.Compensated = append(result.Compensated, name)
			}
		}
	}
}

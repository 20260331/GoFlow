package compensation

import "context"

func compensate(ctx context.Context, steps []Step, result Result) {
	rollbackCtx := context.Background()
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

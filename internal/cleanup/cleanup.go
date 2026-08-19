package cleanup

import (
	"context"
	"time"

	"github.com/goflow/goflow/internal/execution"
)

type Cleaner struct {
	Repository execution.Repository
	Retention  time.Duration
	Delete     func(context.Context, execution.Record) error
}

func (c Cleaner) Run(ctx context.Context) (int, error) {
	if c.Delete == nil {
		return 0, nil
	}
	records, err := c.Repository.List(ctx, execution.Filter{Limit: 10000})
	if err != nil {
		return 0, err
	}
	cutoff := time.Now().UTC().Add(-c.Retention)
	count := 0
	for _, record := range records {
		if (record.Status == execution.Succeeded || record.Status == execution.Failed || record.Status == execution.Canceled) && record.CreatedAt.Before(cutoff) {
			if err := c.Delete(ctx, record); err != nil {
				return count, err
			}
			count++
		}
	}
	return count, nil
}

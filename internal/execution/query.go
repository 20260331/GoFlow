package execution

import (
	"context"
	"sort"
)

type Query struct{ Repository Repository }

func (q Query) ByChain(ctx context.Context, chain string, limit int) ([]Record, error) {
	return q.Repository.List(ctx, Filter{Chain: chain, Limit: limit})
}

func (q Query) Failed(ctx context.Context, limit int) ([]Record, error) {
	result, err := q.Repository.List(ctx, Filter{Status: Failed, Limit: limit})
	if err != nil {
		return nil, err
	}
	sort.Slice(result, func(i, j int) bool { return result[i].CreatedAt.After(result[j].CreatedAt) })
	return result, nil
}

func (q Query) Active(ctx context.Context, limit int) ([]Record, error) {
	return q.Repository.List(ctx, Filter{Status: Running, Limit: limit})
}

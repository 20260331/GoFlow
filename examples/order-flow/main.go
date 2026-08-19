package main

import (
	"context"
	"fmt"
	"time"

	"github.com/goflow/goflow/pkg/goflow"
)

type node struct {
	name  string
	value any
	delay time.Duration
}

func (n node) Name() string { return n.name }

func (n node) Execute(ctx context.Context, exec *goflow.ExecutionContext) error {
	if n.delay > 0 {
		timer := time.NewTimer(n.delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
	if n.value != nil {
		exec.SetOutput(n.name, n.value)
	}
	fmt.Printf("executed %s\n", n.name)
	return nil
}

func main() {
	registry := goflow.NewRegistry()
	for _, item := range []struct {
		name  string
		value any
		delay time.Duration
	}{
		{name: "validateOrder", value: true},
		{name: "reserveStock", delay: 20 * time.Millisecond},
		{name: "chargePayment", delay: 30 * time.Millisecond},
		{name: "sendCoupon", delay: 10 * time.Millisecond},
		{name: "finishOrder"},
	} {
		item := item
		if err := registry.Register(item.name, func() goflow.Node { return node{name: item.name, value: item.value, delay: item.delay} }); err != nil {
			panic(err)
		}
	}
	rules := []byte(`chain orderFlow {
    THEN(validateOrder, reserveStock, WHEN(chargePayment, sendCoupon), finishOrder)
}`)
	engine, err := goflow.New(goflow.Config{Registry: registry, Rules: rules})
	if err != nil {
		panic(err)
	}
	result, err := engine.Execute(context.Background(), "orderFlow", map[string]any{"order_id": "demo-1"})
	if err != nil {
		panic(err)
	}
	fmt.Printf("status=%s traces=%d\n", result.Status, len(result.Trace))
}

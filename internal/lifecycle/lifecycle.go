package lifecycle

import (
	"context"
	"errors"
	"sync"
)

var ErrClosed = errors.New("lifecycle is closed")

type Controller struct {
	mu     sync.Mutex
	closed bool
	wg     sync.WaitGroup
}

func (c *Controller) Begin() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return ErrClosed
	}
	c.wg.Add(1)
	return nil
}

func (c *Controller) End() { c.wg.Done() }

func (c *Controller) Close(ctx context.Context) error {
	c.mu.Lock()
	c.closed = true
	c.mu.Unlock()
	done := make(chan struct{})
	go func() {
		c.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (c *Controller) Closed() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.closed
}

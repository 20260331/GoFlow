package workerpool

import (
	"context"
	"errors"
	"sync"
)

var ErrClosed = errors.New("worker pool is closed")

type Task func(context.Context) error

type Pool struct {
	ctx    context.Context
	cancel context.CancelFunc
	tasks  chan Task
	errs   chan error
	wg     sync.WaitGroup
	mu     sync.RWMutex
	closed bool
}

func New(parent context.Context, workers, queue int) *Pool {
	if workers <= 0 {
		workers = 1
	}
	if queue < workers {
		queue = workers
	}
	ctx, cancel := context.WithCancel(parent)
	p := &Pool{ctx: ctx, cancel: cancel, tasks: make(chan Task, queue), errs: make(chan error, queue)}
	for i := 0; i < workers; i++ {
		p.wg.Add(1)
		go p.worker()
	}
	return p
}

func (p *Pool) Submit(task Task) error {
	p.mu.RLock()
	closed := p.closed
	p.mu.RUnlock()
	if closed {
		return ErrClosed
	}
	select {
	case p.tasks <- task:
		return nil
	case <-p.ctx.Done():
		return p.ctx.Err()
	}
}

func (p *Pool) worker() {
	defer p.wg.Done()
	for {
		select {
		case task, ok := <-p.tasks:
			if !ok {
				return
			}
			if task != nil {
				if err := task(p.ctx); err != nil {
					select {
					case p.errs <- err:
					default:
					}
				}
			}
		case <-p.ctx.Done():
			return
		}
	}
}

func (p *Pool) Errors() <-chan error { return p.errs }

func (p *Pool) Close(ctx context.Context) error {
	p.mu.Lock()
	if !p.closed {
		p.closed = true
		close(p.tasks)
		p.cancel()
	}
	p.mu.Unlock()
	done := make(chan struct{})
	go func() { p.wg.Wait(); close(done) }()
	select {
	case <-done:
		close(p.errs)
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

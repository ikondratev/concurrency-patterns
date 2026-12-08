package wp

import (
	"context"
	"fmt"
	"runtime/debug"
	"sync"
	"sync/atomic"
)

type Cfg interface {
	Validate()
	QueueSize()int
	ErrBuf()int
	Workers()int
}

type Pool struct {
	tasks chan task
	errs  chan error
	stop  chan struct{}
	done  chan struct{}

	wg sync.WaitGroup
	once sync.Once
	droppedErrors atomic.Uint64
}

type task struct {
	ctx context.Context //nolint:containedctx
	fn func(ctx context.Context) error
}

func NewPool(cfg Cfg) *Pool {
	cfg.Validate()

	p := &Pool {
		tasks: make(chan task, cfg.QueueSize()),
		errs:  make(chan error, cfg.ErrBuf()),
		stop:  make(chan struct{}),
		done:  make(chan struct{}),
	}

	p.wg.Add(cfg.Workers())
	for range cfg.Workers() {
		go p.worker()
	}

	return p
}

func (p *Pool) Submit(ctx context.Context, fn func(ctx context.Context) error) error {
	if fn == nil {
		return ErrNilTask
	}

	select {
	case <- p.stop:
		return ErrPoolClosed
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	t := task{ctx: ctx, fn: fn}

	select {
	case p.tasks <- t:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-p.stop:
		return ErrPoolClosed
	}
}

func (p *Pool) Shutdown(ctx context.Context) error {
	called := false
	p.once.Do(func() {
		called = true
		close(p.stop)
	})
	if !called {
		return ErrAlreadyShutdown
	}

	drained := make(chan struct{})
	go func() {
		p.wg.Wait()
		close(drained)
	}()

	select {
	case <-drained:
		return nil
	case <-ctx.Done():
		close(p.done)
		<-drained
		return fmt.Errorf("workerpool: time limit for draine: %w", ctx.Err())
	}
}

func (p *Pool) CloseErrs() {
	close(p.errs)
}

func (p *Pool) Errors() <-chan error {
	 return p.errs
}

func (p *Pool) DroppedErrors() uint64 {
	 return p.droppedErrors.Load() 
}
 

func (p *Pool) worker() {
	defer p.wg.Done()

	for {
		select {
		case <- p.done:
			return
		case t := <-p.tasks:
			p.runTask(t)
		case <-p.stop:
			p.drainAndExit()
			return
		}
	}
}

func (p *Pool) drainAndExit() {
	for {
		select {
		case <- p.done:
			return
		case t := <-p.tasks:
			p.runTask(t)
		default:
			return
		}
	}
}

func (p *Pool) runTask(t task) {
	defer func() {
		if r := recover(); r != nil {
			p.sendErr(&PanicError{Recovered: r, Stack: debug.Stack()})
		}
	}()

	if err := t.ctx.Err(); err != nil {
		p.sendErr(fmt.Errorf("workerpool: task's ctx was removed before run %w", err))
	}

	if err := t.fn(t.ctx); err != nil { 
		p.sendErr(err) 
	}
}

func (p *Pool) sendErr(err error) {
	select {
	case p.errs <- err:
	default: p.droppedErrors.Add(1)
	}
}



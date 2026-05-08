package concurrency

import (
	"context"
	"errors"
	"fmt"
	"runtime/debug"
	"sync"
	"time"

	"go.uber.org/zap"
)

type Runner struct {
	mu         sync.Mutex
	wg         sync.WaitGroup
	ctx        context.Context //nolint:containedctx
	cancel     context.CancelFunc
	closed     bool
	fatalErrCh chan error
	fatalOnce  sync.Once
	logger     *zap.Logger
}

func NewRunner(parent context.Context, logger *zap.Logger) *Runner {
	ctx, cancel := context.WithCancel(parent)
	return &Runner{
		ctx:        ctx,
		cancel:     cancel,
		fatalErrCh: make(chan error, 1),
		logger:     logger.With(zap.String("component", "bg_runner")),
	}
}

func (r *Runner) Go(name string, fn func(context.Context) error) {
	r.start(name, false, fn)
}

func (r *Runner) GoCritical(name string, fn func(context.Context) error) {
	r.start(name, true, fn)
}

func (r *Runner) start(name string, critical bool, fn func(context.Context) error) {
	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		r.logger.Warn("Runner.Go called after shutdown — task dropped", zap.String("task", name))
		return
	}
	r.wg.Add(1)
	r.mu.Unlock()

	go func() {
		defer r.wg.Done()
		defer func() {
			if rec := recover(); rec != nil {
				err := fmt.Errorf("panic in background task %q: %v", name, rec)
				r.logger.Error("panic in background task",
					zap.String("task", name),
					zap.Any("panic", rec),
					zap.ByteString("stack", debug.Stack()),
				)
				if critical {
					r.signalFatal(err)
				}
			}
		}()

		err := fn(r.ctx)
		if err == nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			r.logger.Debug("background task exited", zap.String("task", name))
			return
		}
		r.logger.Error("background task returned error",
			zap.String("task", name),
			zap.Error(err),
		)
		if critical {
			r.signalFatal(fmt.Errorf("critical task %q: %w", name, err))
		}
	}()
}

func (r *Runner) signalFatal(err error) {
	r.fatalOnce.Do(func() {
		select {
		case r.fatalErrCh <- err:
		default:
		}
		r.cancel()
	})
}

func (r *Runner) Done() <-chan error { return r.fatalErrCh }

func (r *Runner) Shutdown(deadline time.Duration) error {
	r.mu.Lock()
	r.closed = true
	r.mu.Unlock()
	r.cancel()

	done := make(chan struct{})
	go func() {
		r.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		r.logger.Info("background runner drained")
		return nil
	case <-time.After(deadline):
		return fmt.Errorf("background runner shutdown timed out after %s", deadline)
	}
}

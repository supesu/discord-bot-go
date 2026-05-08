package concurrency_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zaptest"

	"github.com/supesu/discord-bot/infrastructure/concurrency"
)

func TestGo_RunsAndDrains(t *testing.T) {
	t.Parallel()
	r := concurrency.NewRunner(context.Background(), zaptest.NewLogger(t))
	var ran atomic.Bool
	r.Go("ok", func(_ context.Context) error {
		ran.Store(true)
		return nil
	})
	if err := r.Shutdown(time.Second); err != nil {
		t.Fatalf("shutdown: %v", err)
	}
	if !ran.Load() {
		t.Error("task didn't run")
	}
}

func TestGo_NonCriticalErrorDoesNotSignalFatal(t *testing.T) {
	t.Parallel()
	r := concurrency.NewRunner(context.Background(), zaptest.NewLogger(t))
	r.Go("fail", func(_ context.Context) error { return errors.New("nope") })
	if err := r.Shutdown(time.Second); err != nil {
		t.Fatalf("shutdown: %v", err)
	}
	select {
	case err := <-r.Done():
		t.Fatalf("non-critical must not signal fatal, got: %v", err)
	default:
	}
}

func TestGoCritical_ErrorSignalsFatal(t *testing.T) {
	t.Parallel()
	r := concurrency.NewRunner(context.Background(), zaptest.NewLogger(t))
	want := errors.New("boom")
	r.GoCritical("crit", func(_ context.Context) error { return want })
	select {
	case err := <-r.Done():
		if !errors.Is(err, want) {
			t.Errorf("error: got %v want wraps %v", err, want)
		}
	case <-time.After(time.Second):
		t.Fatal("fatal channel not signalled")
	}
	_ = r.Shutdown(time.Second)
}

func TestGoCritical_PanicSignalsFatalAndCancelsOthers(t *testing.T) {
	t.Parallel()
	r := concurrency.NewRunner(context.Background(), zaptest.NewLogger(t))

	otherDone := make(chan struct{})
	r.Go("other", func(ctx context.Context) error {
		<-ctx.Done()
		close(otherDone)
		return ctx.Err()
	})

	r.GoCritical("explode", func(_ context.Context) error {
		panic("fire")
	})

	select {
	case err := <-r.Done():
		if err == nil {
			t.Fatal("expected non-nil fatal error")
		}
	case <-time.After(time.Second):
		t.Fatal("no fatal signal from panic")
	}

	select {
	case <-otherDone:
	case <-time.After(time.Second):
		t.Fatal("other task wasn't cancelled")
	}
	_ = r.Shutdown(time.Second)
}

func TestShutdown_TimeoutReturnsError(t *testing.T) {
	t.Parallel()
	r := concurrency.NewRunner(context.Background(), zap.NewNop())

	released := make(chan struct{})
	done := make(chan struct{})
	r.Go("hang", func(_ context.Context) error {
		defer close(done)
		<-released
		return nil
	})

	err := r.Shutdown(50 * time.Millisecond)
	if err == nil {
		t.Fatal("expected timeout error")
	}
	close(released)
	<-done
}

func TestGo_AfterShutdownDropsTask(t *testing.T) {
	t.Parallel()
	r := concurrency.NewRunner(context.Background(), zap.NewNop())
	if err := r.Shutdown(time.Second); err != nil {
		t.Fatalf("shutdown: %v", err)
	}
	var ran atomic.Bool
	r.Go("late", func(_ context.Context) error {
		ran.Store(true)
		return nil
	})
	time.Sleep(20 * time.Millisecond)
	if ran.Load() {
		t.Error("task ran after shutdown")
	}
}

func TestParentCancellationCancelsTasks(t *testing.T) {
	t.Parallel()
	parent, cancel := context.WithCancel(context.Background())
	r := concurrency.NewRunner(parent, zaptest.NewLogger(t))

	cancelled := make(chan struct{})
	r.Go("listener", func(ctx context.Context) error {
		<-ctx.Done()
		close(cancelled)
		return ctx.Err()
	})

	cancel()
	select {
	case <-cancelled:
	case <-time.After(time.Second):
		t.Fatal("task not cancelled when parent ctx cancelled")
	}
	_ = r.Shutdown(time.Second)
}

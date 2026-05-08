package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	apidiscord "github.com/supesu/discord-bot/api/discord"
	"github.com/supesu/discord-bot/domain/build"
	"github.com/supesu/discord-bot/infrastructure/buildinfo"
	"github.com/supesu/discord-bot/infrastructure/concurrency"
	"github.com/supesu/discord-bot/infrastructure/config"
	infradiscord "github.com/supesu/discord-bot/infrastructure/discord"
	"github.com/supesu/discord-bot/infrastructure/logger"
	"github.com/supesu/discord-bot/usecases/help"
	"github.com/supesu/discord-bot/usecases/ping"
	"github.com/supesu/discord-bot/usecases/version"
)

const (
	syncTimeout       = 30 * time.Second
	heartbeatInterval = 60 * time.Second
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "fatal: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}
	log := logger.New(cfg.LogLevel)
	defer func() { _ = log.Sync() }()

	info := buildinfo.Get()
	log.Info("starting", zap.String("build", info.String()))

	signalCtx, stopSignals := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stopSignals()

	runner := concurrency.NewRunner(signalCtx, log)
	session, err := infradiscord.NewSession(cfg.DiscordToken, log)
	if err != nil {
		return fmt.Errorf("session: %w", err)
	}
	registry := infradiscord.NewRegistry(signalCtx, log, cfg.HandlerTimeout)

	if err := registerCommands(registry, session, info); err != nil {
		return fmt.Errorf("register: %w", err)
	}

	session.AddReadyHandler(infradiscord.OnReady(signalCtx, log))
	session.AddInteractionHandler(registry.Dispatch)

	if err := session.Open(); err != nil {
		return err
	}
	log.Info("gateway opened")

	syncCtx, cancelSync := context.WithTimeout(signalCtx, syncTimeout)
	if err := registry.Sync(syncCtx, session.Underlying(), cfg.DevGuildID); err != nil {
		cancelSync()
		_ = session.Close()
		return fmt.Errorf("sync: %w", err)
	}
	cancelSync()

	startBackgroundTasks(runner, session, log)

	log.Info("running; send SIGINT or SIGTERM to stop")
	waitForShutdown(signalCtx, runner, log)

	return shutdown(runner, registry, session, cfg.ShutdownGrace, log)
}

func registerCommands(reg *infradiscord.Registry, session *infradiscord.Session, info build.Info) error {
	ucs := apidiscord.UseCases{
		Ping:    ping.New(session.Underlying()),
		Version: version.New(info),
		Help:    help.New(reg),
	}
	return apidiscord.RegisterAll(reg, ucs)
}

func startBackgroundTasks(runner *concurrency.Runner, session *infradiscord.Session, log *zap.Logger) {
	runner.Go("heartbeat-monitor", func(ctx context.Context) error {
		t := time.NewTicker(heartbeatInterval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-t.C:
				log.Info("heartbeat",
					zap.Duration("latency", session.Underlying().HeartbeatLatency()))
			}
		}
	})
}

func waitForShutdown(ctx context.Context, runner *concurrency.Runner, log *zap.Logger) {
	select {
	case err := <-runner.Done():
		log.Error("fatal background error", zap.Error(err))
	case <-ctx.Done():
		log.Info("shutdown signal received")
	}
}

func shutdown(
	runner *concurrency.Runner,
	registry *infradiscord.Registry,
	session *infradiscord.Session,
	grace time.Duration,
	log *zap.Logger,
) error {
	drainErr := runner.Shutdown(grace)
	dispatchErr := registry.Wait(grace)
	closeErr := session.Close()

	errs := make([]error, 0, 3)
	if drainErr != nil {
		errs = append(errs, fmt.Errorf("drain: %w", drainErr))
	}
	if dispatchErr != nil {
		errs = append(errs, fmt.Errorf("dispatch: %w", dispatchErr))
	}
	if closeErr != nil {
		errs = append(errs, fmt.Errorf("close: %w", closeErr))
	}
	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	log.Info("stopped cleanly")
	return nil
}

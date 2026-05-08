package config

import (
	"errors"
	"fmt"
	"os"
	"time"

	"go.uber.org/zap/zapcore"
)

type Config struct {
	DiscordToken   string
	DevGuildID     string
	LogLevel       zapcore.Level
	HandlerTimeout time.Duration
	ShutdownGrace  time.Duration
}

const (
	defaultLogLevel       = zapcore.InfoLevel
	defaultHandlerTimeout = 3 * time.Second
	defaultShutdownGrace  = 10 * time.Second
)

func Load() (Config, error) {
	return load(os.Getenv)
}

func load(getenv func(string) string) (Config, error) {
	cfg := Config{
		DiscordToken:   getenv("DISCORD_TOKEN"),
		DevGuildID:     getenv("DEV_GUILD_ID"),
		LogLevel:       defaultLogLevel,
		HandlerTimeout: defaultHandlerTimeout,
		ShutdownGrace:  defaultShutdownGrace,
	}

	if v := getenv("LOG_LEVEL"); v != "" {
		lvl, err := zapcore.ParseLevel(v)
		if err != nil {
			return Config{}, fmt.Errorf("LOG_LEVEL: %w", err)
		}
		cfg.LogLevel = lvl
	}
	if v := getenv("HANDLER_TIMEOUT"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return Config{}, fmt.Errorf("HANDLER_TIMEOUT: %w", err)
		}
		cfg.HandlerTimeout = d
	}
	if v := getenv("SHUTDOWN_GRACE"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return Config{}, fmt.Errorf("SHUTDOWN_GRACE: %w", err)
		}
		cfg.ShutdownGrace = d
	}

	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) validate() error {
	if c.DiscordToken == "" {
		return errors.New("DISCORD_TOKEN is required")
	}
	if c.HandlerTimeout <= 0 {
		return errors.New("HANDLER_TIMEOUT must be positive")
	}
	if c.HandlerTimeout > 15*time.Minute {
		return errors.New("HANDLER_TIMEOUT exceeds Discord's followup window (15m)")
	}
	if c.ShutdownGrace <= 0 {
		return errors.New("SHUTDOWN_GRACE must be positive")
	}
	return nil
}

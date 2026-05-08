package config

import (
	"strings"
	"testing"
	"time"

	"go.uber.org/zap/zapcore"
)

func envMap(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestLoad_DefaultsApplied(t *testing.T) {
	t.Parallel()
	cfg, err := load(envMap(map[string]string{"DISCORD_TOKEN": "tok"}))
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if cfg.DiscordToken != "tok" {
		t.Errorf("token: got %q", cfg.DiscordToken)
	}
	if cfg.LogLevel != zapcore.InfoLevel {
		t.Errorf("level: got %v want INFO", cfg.LogLevel)
	}
	if cfg.HandlerTimeout != 3*time.Second {
		t.Errorf("handler timeout: got %v", cfg.HandlerTimeout)
	}
	if cfg.ShutdownGrace != 10*time.Second {
		t.Errorf("shutdown grace: got %v", cfg.ShutdownGrace)
	}
}

func TestLoad_AllOverrides(t *testing.T) {
	t.Parallel()
	cfg, err := load(envMap(map[string]string{
		"DISCORD_TOKEN":   "tok",
		"DEV_GUILD_ID":    "g123",
		"LOG_LEVEL":       "debug",
		"HANDLER_TIMEOUT": "5s",
		"SHUTDOWN_GRACE":  "30s",
	}))
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if cfg.DevGuildID != "g123" || cfg.LogLevel != zapcore.DebugLevel ||
		cfg.HandlerTimeout != 5*time.Second || cfg.ShutdownGrace != 30*time.Second {
		t.Errorf("overrides not applied: %+v", cfg)
	}
}

func TestLoad_MissingTokenFails(t *testing.T) {
	t.Parallel()
	_, err := load(envMap(map[string]string{}))
	if err == nil || !strings.Contains(err.Error(), "DISCORD_TOKEN") {
		t.Errorf("expected DISCORD_TOKEN error, got: %v", err)
	}
}

func TestLoad_InvalidLevel(t *testing.T) {
	t.Parallel()
	_, err := load(envMap(map[string]string{
		"DISCORD_TOKEN": "tok",
		"LOG_LEVEL":     "louder",
	}))
	if err == nil || !strings.Contains(err.Error(), "LOG_LEVEL") {
		t.Errorf("expected LOG_LEVEL error, got: %v", err)
	}
}

func TestLoad_InvalidDuration(t *testing.T) {
	t.Parallel()
	_, err := load(envMap(map[string]string{
		"DISCORD_TOKEN":   "tok",
		"HANDLER_TIMEOUT": "soon",
	}))
	if err == nil || !strings.Contains(err.Error(), "HANDLER_TIMEOUT") {
		t.Errorf("expected HANDLER_TIMEOUT error, got: %v", err)
	}
}

func TestLoad_InvalidShutdownDuration(t *testing.T) {
	t.Parallel()
	_, err := load(envMap(map[string]string{
		"DISCORD_TOKEN":  "tok",
		"SHUTDOWN_GRACE": "soon",
	}))
	if err == nil || !strings.Contains(err.Error(), "SHUTDOWN_GRACE") {
		t.Errorf("expected SHUTDOWN_GRACE error, got: %v", err)
	}
}

func TestValidate_HandlerTimeoutBounds(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		d    time.Duration
		ok   bool
	}{
		{"zero", 0, false},
		{"negative", -1 * time.Second, false},
		{"normal", 3 * time.Second, true},
		{"upper", 15 * time.Minute, true},
		{"too-large", 16 * time.Minute, false},
	}
	for _, tc := range cases {
		c := Config{
			DiscordToken:   "tok",
			HandlerTimeout: tc.d,
			ShutdownGrace:  time.Second,
		}
		err := c.validate()
		if tc.ok && err != nil {
			t.Errorf("%s: unexpected error: %v", tc.name, err)
		}
		if !tc.ok && err == nil {
			t.Errorf("%s: expected error", tc.name)
		}
	}
}

func TestValidate_ShutdownGraceBounds(t *testing.T) {
	t.Parallel()
	c := Config{
		DiscordToken:   "tok",
		HandlerTimeout: time.Second,
		ShutdownGrace:  0,
	}
	if err := c.validate(); err == nil {
		t.Error("expected error for zero ShutdownGrace")
	}
}

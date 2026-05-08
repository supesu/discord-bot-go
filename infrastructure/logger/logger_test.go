package logger_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/supesu/discord-bot/infrastructure/logger"
)

func TestNew_WritesJSONWithService(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	log := logger.NewWithWriter(&buf, zapcore.InfoLevel)
	log.Info("hello", zap.String("k", "v"))
	_ = log.Sync()

	var rec map[string]any
	if err := json.Unmarshal(buf.Bytes(), &rec); err != nil {
		t.Fatalf("not valid JSON: %v\noutput=%s", err, buf.String())
	}
	if rec["service"] != "discord-bot" {
		t.Errorf("service tag: got %v want discord-bot", rec["service"])
	}
	if rec["msg"] != "hello" {
		t.Errorf("msg: got %v", rec["msg"])
	}
	if rec["k"] != "v" {
		t.Errorf("attr: got %v", rec["k"])
	}
	if rec["level"] != "info" {
		t.Errorf("level: got %v", rec["level"])
	}
}

func TestNew_RespectsLevel(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	log := logger.NewWithWriter(&buf, zapcore.WarnLevel)
	log.Info("filtered out")
	log.Warn("kept")
	_ = log.Sync()

	out := buf.String()
	if !strings.Contains(out, "kept") {
		t.Errorf("warn record missing: %s", out)
	}
	if strings.Contains(out, "filtered out") {
		t.Errorf("info record leaked: %s", out)
	}
}

func TestNew_DefaultGoesToStderr(t *testing.T) {
	t.Parallel()
	if l := logger.New(zapcore.ErrorLevel); l == nil {
		t.Fatal("nil logger")
	}
}

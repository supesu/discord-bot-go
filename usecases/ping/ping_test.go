package ping_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/supesu/discord-bot/domain/command"
	"github.com/supesu/discord-bot/usecases/ping"
)

type fakeLatency struct{ d time.Duration }

func (f fakeLatency) HeartbeatLatency() time.Duration { return f.d }

func TestExecute_RendersLatency(t *testing.T) {
	t.Parallel()
	uc := ping.New(fakeLatency{d: 42 * time.Millisecond})
	got, err := uc.Execute(context.Background(), command.Invocation{})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if !strings.Contains(got.Content, "Pong!") {
		t.Errorf("missing Pong: %q", got.Content)
	}
	if !strings.Contains(got.Content, "42ms") {
		t.Errorf("missing latency: %q", got.Content)
	}
}

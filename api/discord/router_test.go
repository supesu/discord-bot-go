package discord_test

import (
	"context"
	"testing"
	"time"

	"go.uber.org/zap/zaptest"

	apidiscord "github.com/supesu/discord-bot/api/discord"
	"github.com/supesu/discord-bot/domain/build"
	discordinfra "github.com/supesu/discord-bot/infrastructure/discord"
	"github.com/supesu/discord-bot/usecases/help"
	"github.com/supesu/discord-bot/usecases/ping"
	"github.com/supesu/discord-bot/usecases/version"
)

type fakeLatency struct{}

func (fakeLatency) HeartbeatLatency() time.Duration { return time.Millisecond }

func TestRegisterAll_AllRegistered(t *testing.T) {
	t.Parallel()
	reg := discordinfra.NewRegistry(context.Background(), zaptest.NewLogger(t), time.Second)

	uc := apidiscord.UseCases{
		Ping:    ping.New(fakeLatency{}),
		Version: version.New(build.Info{Version: "v0", Commit: "c0", Date: "d0"}),
		Help:    help.New(reg),
	}
	if err := apidiscord.RegisterAll(reg, uc); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}

	specs := reg.Specs()
	gotNames := make(map[string]bool, len(specs))
	for _, s := range specs {
		gotNames[s.Name] = true
	}
	for _, want := range []string{"ping", "version", "help"} {
		if !gotNames[want] {
			t.Errorf("expected %q registered; got %v", want, gotNames)
		}
	}
}

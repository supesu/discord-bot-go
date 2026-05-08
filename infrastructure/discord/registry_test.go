package discord

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/bwmarrin/discordgo"
	"go.uber.org/zap/zaptest"

	"github.com/supesu/discord-bot/domain/command"
)

func newReg(t *testing.T) *Registry {
	t.Helper()
	return NewRegistry(context.Background(), zaptest.NewLogger(t), time.Second)
}

func okHandler() command.Handler {
	return command.HandlerFunc(func(_ context.Context, _ command.Invocation) (command.Result, error) {
		return command.Result{Content: "ok"}, nil
	})
}

func TestRegister_Valid(t *testing.T) {
	t.Parallel()
	r := newReg(t)
	if err := r.Register(command.Spec{Name: "ping", Description: "x"}, okHandler()); err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	specs := r.Specs()
	if len(specs) != 1 || specs[0].Name != "ping" {
		t.Errorf("Specs(): %+v", specs)
	}
}

func TestRegister_Validation(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		spec    command.Spec
		handler command.Handler
		wantSub string
	}{
		{"empty-name", command.Spec{Name: "", Description: "x"}, okHandler(), "invalid name"},
		{"upper-name", command.Spec{Name: "Ping", Description: "x"}, okHandler(), "invalid name"},
		{"long-name", command.Spec{Name: strings.Repeat("a", 33), Description: "x"}, okHandler(), "invalid name"},
		{"empty-desc", command.Spec{Name: "ping", Description: ""}, okHandler(), "description length"},
		{"long-desc", command.Spec{Name: "ping", Description: strings.Repeat("a", 101)}, okHandler(), "description length"},
		{"nil-handler", command.Spec{Name: "ping", Description: "x"}, nil, "handler is nil"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := newReg(t)
			err := r.Register(tc.spec, tc.handler)
			if err == nil {
				t.Fatal("expected error")
			}
			if !strings.Contains(err.Error(), tc.wantSub) {
				t.Errorf("error %q missing %q", err.Error(), tc.wantSub)
			}
		})
	}
}

func TestRegister_Duplicate(t *testing.T) {
	t.Parallel()
	r := newReg(t)
	spec := command.Spec{Name: "ping", Description: "x"}
	if err := r.Register(spec, okHandler()); err != nil {
		t.Fatalf("first: %v", err)
	}
	err := r.Register(spec, okHandler())
	if err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Errorf("expected duplicate error, got: %v", err)
	}
}

func TestSpecs_Sorted(t *testing.T) {
	t.Parallel()
	r := newReg(t)
	if err := r.Register(command.Spec{Name: "zoo", Description: "z"}, okHandler()); err != nil {
		t.Fatal(err)
	}
	if err := r.Register(command.Spec{Name: "alpha", Description: "a"}, okHandler()); err != nil {
		t.Fatal(err)
	}
	specs := r.Specs()
	if specs[0].Name != "alpha" || specs[1].Name != "zoo" {
		t.Errorf("not sorted: %+v", specs)
	}
}

func TestWirePayload_PermissionsPropagated(t *testing.T) {
	t.Parallel()
	r := newReg(t)
	if err := r.Register(command.Spec{Name: "kick", Description: "k", Permissions: 0x10}, okHandler()); err != nil {
		t.Fatal(err)
	}
	wire := r.wirePayload()
	if len(wire) != 1 {
		t.Fatalf("len: %d", len(wire))
	}
	if wire[0].DefaultMemberPermissions == nil || *wire[0].DefaultMemberPermissions != 0x10 {
		t.Errorf("perms not propagated: %v", wire[0].DefaultMemberPermissions)
	}
}

func commandInteraction(name string) *discordgo.InteractionCreate {
	return &discordgo.InteractionCreate{Interaction: &discordgo.Interaction{
		Type: discordgo.InteractionApplicationCommand,
		Data: discordgo.ApplicationCommandInteractionData{Name: name},
	}}
}

func TestRunHandler_RecoversFromPanic(t *testing.T) {
	t.Parallel()
	logger := zaptest.NewLogger(t)
	h := command.HandlerFunc(func(_ context.Context, _ command.Invocation) (command.Result, error) {
		panic("boom")
	})
	_, err := runHandler(context.Background(), h, commandInteraction("any"), logger)
	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Errorf("expected panic captured, got: %v", err)
	}
}

func TestRunHandler_PropagatesError(t *testing.T) {
	t.Parallel()
	logger := zaptest.NewLogger(t)
	want := errors.New("nope")
	h := command.HandlerFunc(func(_ context.Context, _ command.Invocation) (command.Result, error) {
		return command.Result{}, want
	})
	_, err := runHandler(context.Background(), h, commandInteraction("any"), logger)
	if !errors.Is(err, want) {
		t.Errorf("err: got %v want %v", err, want)
	}
}

func TestRunHandler_PassesThroughInvocationFields(t *testing.T) {
	t.Parallel()
	logger := zaptest.NewLogger(t)
	var got command.Invocation
	h := command.HandlerFunc(func(_ context.Context, in command.Invocation) (command.Result, error) {
		got = in
		return command.Result{}, nil
	})
	i := &discordgo.InteractionCreate{Interaction: &discordgo.Interaction{
		Type:      discordgo.InteractionApplicationCommand,
		GuildID:   "g1",
		ChannelID: "c1",
		Member:    &discordgo.Member{User: &discordgo.User{ID: "u1"}},
		Data:      discordgo.ApplicationCommandInteractionData{Name: "ping"},
	}}
	if _, err := runHandler(context.Background(), h, i, logger); err != nil {
		t.Fatalf("err: %v", err)
	}
	if got.UserID != "u1" || got.GuildID != "g1" || got.ChannelID != "c1" {
		t.Errorf("invocation fields: %+v", got)
	}
}

func TestGuildOrGlobal(t *testing.T) {
	t.Parallel()
	if guildOrGlobal("") != "global" {
		t.Error("empty -> global")
	}
	if guildOrGlobal("g1") != "g1" {
		t.Error("non-empty -> passthrough")
	}
}

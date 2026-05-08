package help_test

import (
	"context"
	"strings"
	"testing"

	"github.com/supesu/discord-bot/domain/command"
	"github.com/supesu/discord-bot/usecases/help"
)

type stubLister struct{ specs []command.Spec }

func (s stubLister) Specs() []command.Spec { return s.specs }

func TestExecute_Empty(t *testing.T) {
	t.Parallel()
	uc := help.New(stubLister{})
	res, err := uc.Execute(context.Background(), command.Invocation{})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if !res.Ephemeral {
		t.Error("empty help should be ephemeral")
	}
	if !strings.Contains(res.Content, "No commands") {
		t.Errorf("content: %q", res.Content)
	}
	if res.Embed != nil {
		t.Error("empty help should not have embed")
	}
}

func TestExecute_RendersSpecs(t *testing.T) {
	t.Parallel()
	uc := help.New(stubLister{specs: []command.Spec{
		{Name: "ping", Description: "check liveness"},
		{Name: "echo", Description: "say it back"},
	}})
	res, err := uc.Execute(context.Background(), command.Invocation{})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if res.Embed == nil {
		t.Fatal("expected embed")
	}
	d := res.Embed.Description
	for _, want := range []string{"/ping", "check liveness", "/echo", "say it back"} {
		if !strings.Contains(d, want) {
			t.Errorf("description missing %q in: %s", want, d)
		}
	}
}

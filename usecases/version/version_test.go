package version_test

import (
	"context"
	"strings"
	"testing"

	"github.com/supesu/discord-bot/domain/build"
	"github.com/supesu/discord-bot/domain/command"
	"github.com/supesu/discord-bot/usecases/version"
)

func TestExecute_RendersAllFields(t *testing.T) {
	t.Parallel()
	uc := version.New(build.Info{Version: "v1.0.0", Commit: "abc1234", Date: "2026-05-08"})
	res, err := uc.Execute(context.Background(), command.Invocation{})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if res.Embed == nil {
		t.Fatal("embed is nil")
	}
	if res.Embed.Title != "Build Info" {
		t.Errorf("title: %q", res.Embed.Title)
	}
	if len(res.Embed.Fields) != 3 {
		t.Fatalf("fields count: %d", len(res.Embed.Fields))
	}
	for _, want := range []string{"v1.0.0", "abc1234", "2026-05-08"} {
		joined := joinFields(res.Embed.Fields)
		if !strings.Contains(joined, want) {
			t.Errorf("fields missing %q in %q", want, joined)
		}
	}
}

func joinFields(fields []command.EmbedField) string {
	var b strings.Builder
	for _, f := range fields {
		b.WriteString(f.Value)
		b.WriteByte('|')
	}
	return b.String()
}

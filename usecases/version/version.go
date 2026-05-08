package version

import (
	"context"

	"github.com/supesu/discord-bot/domain/build"
	"github.com/supesu/discord-bot/domain/command"
)

const embedColor = 0x5865F2

type UseCase struct {
	info build.Info
}

func New(info build.Info) *UseCase { return &UseCase{info: info} }

func (u *UseCase) Execute(_ context.Context, _ command.Invocation) (command.Result, error) {
	return command.Result{
		Embed: &command.Embed{
			Title: "Build Info",
			Color: embedColor,
			Fields: []command.EmbedField{
				{Name: "Version", Value: code(u.info.Version), Inline: true},
				{Name: "Commit", Value: code(u.info.Commit), Inline: true},
				{Name: "Date", Value: code(u.info.Date), Inline: true},
			},
		},
	}, nil
}

func code(s string) string { return "`" + s + "`" }

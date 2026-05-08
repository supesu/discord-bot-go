package help

import (
	"context"
	"strings"

	"github.com/supesu/discord-bot/domain/command"
)

const embedColor = 0x57F287

type SpecLister interface {
	Specs() []command.Spec
}

type UseCase struct {
	lister SpecLister
}

func New(lister SpecLister) *UseCase { return &UseCase{lister: lister} }

func (u *UseCase) Execute(_ context.Context, _ command.Invocation) (command.Result, error) {
	specs := u.lister.Specs()
	if len(specs) == 0 {
		return command.Result{Content: "No commands are registered.", Ephemeral: true}, nil
	}
	var b strings.Builder
	for _, s := range specs {
		b.WriteString("**/")
		b.WriteString(s.Name)
		b.WriteString("** — ")
		b.WriteString(s.Description)
		b.WriteByte('\n')
	}
	return command.Result{
		Embed: &command.Embed{
			Title:       "Available Commands",
			Description: b.String(),
			Color:       embedColor,
		},
	}, nil
}

package discord

import (
	"github.com/supesu/discord-bot/domain/command"
	discordinfra "github.com/supesu/discord-bot/infrastructure/discord"
	"github.com/supesu/discord-bot/usecases/version"
)

func RegisterVersion(reg *discordinfra.Registry, uc *version.UseCase) error {
	return reg.Register(command.Spec{
		Name:        "version",
		Description: "Show the bot's build version, commit, and date.",
	}, uc)
}

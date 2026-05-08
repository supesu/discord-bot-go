package discord

import (
	"github.com/supesu/discord-bot/domain/command"
	discordinfra "github.com/supesu/discord-bot/infrastructure/discord"
	"github.com/supesu/discord-bot/usecases/help"
)

func RegisterHelp(reg *discordinfra.Registry, uc *help.UseCase) error {
	return reg.Register(command.Spec{
		Name:        "help",
		Description: "List the bot's available commands.",
	}, uc)
}

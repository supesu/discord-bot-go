package discord

import (
	"github.com/supesu/discord-bot/domain/command"
	discordinfra "github.com/supesu/discord-bot/infrastructure/discord"
	"github.com/supesu/discord-bot/usecases/ping"
)

func RegisterPing(reg *discordinfra.Registry, uc *ping.UseCase) error {
	return reg.Register(command.Spec{
		Name:        "ping",
		Description: "Check that the bot is alive and report gateway latency.",
	}, uc)
}

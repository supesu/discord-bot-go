package discord

import (
	"fmt"

	discordinfra "github.com/supesu/discord-bot/infrastructure/discord"
	"github.com/supesu/discord-bot/usecases/help"
	"github.com/supesu/discord-bot/usecases/ping"
	"github.com/supesu/discord-bot/usecases/version"
)

type UseCases struct {
	Ping    *ping.UseCase
	Version *version.UseCase
	Help    *help.UseCase
}

func RegisterAll(reg *discordinfra.Registry, uc UseCases) error {
	if err := RegisterPing(reg, uc.Ping); err != nil {
		return fmt.Errorf("ping: %w", err)
	}
	if err := RegisterVersion(reg, uc.Version); err != nil {
		return fmt.Errorf("version: %w", err)
	}
	if err := RegisterHelp(reg, uc.Help); err != nil {
		return fmt.Errorf("help: %w", err)
	}
	return nil
}

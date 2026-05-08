package discord

import (
	"context"
	"sync"

	"github.com/bwmarrin/discordgo"
	"go.uber.org/zap"
)

func OnReady(ctx context.Context, logger *zap.Logger) func(*discordgo.Session, *discordgo.Ready) {
	scoped := logger.With(zap.String("component", "discord_ready"))
	var once sync.Once
	return func(s *discordgo.Session, r *discordgo.Ready) {
		scoped.Info("gateway ready",
			zap.String("user", r.User.Username),
			zap.String("user_id", r.User.ID),
			zap.Int("guild_count", len(r.Guilds)),
		)
		if ctx.Err() != nil {
			return
		}
		once.Do(func() {
			if err := s.UpdateGameStatus(0, "/help"); err != nil {
				scoped.Warn("failed to set presence", zap.Error(err))
			}
		})
	}
}

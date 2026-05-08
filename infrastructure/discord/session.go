package discord

import (
	"fmt"

	"github.com/bwmarrin/discordgo"
	"go.uber.org/zap"

	"github.com/supesu/discord-bot/infrastructure/assert"
)

type Session struct {
	underlying *discordgo.Session
	logger     *zap.Logger
}

func NewSession(token string, logger *zap.Logger) (*Session, error) {
	assert.NotEmpty(token, "token")
	assert.NotNil(logger, "logger")

	s, err := discordgo.New("Bot " + token)
	if err != nil {
		return nil, fmt.Errorf("discordgo.New: %w", err)
	}
	s.Identify.Intents = discordgo.IntentsGuilds
	s.ShouldReconnectOnError = true

	return &Session{underlying: s, logger: logger.With(zap.String("component", "discord_session"))}, nil
}

func (s *Session) Underlying() *discordgo.Session { return s.underlying }

func (s *Session) AddInteractionHandler(h func(*discordgo.Session, *discordgo.InteractionCreate)) {
	s.underlying.AddHandler(h)
}

func (s *Session) AddReadyHandler(h func(*discordgo.Session, *discordgo.Ready)) {
	s.underlying.AddHandler(h)
}

func (s *Session) Open() error {
	if err := s.underlying.Open(); err != nil {
		return fmt.Errorf("session.Open: %w", err)
	}
	return nil
}

func (s *Session) Close() error {
	if err := s.underlying.Close(); err != nil {
		return fmt.Errorf("session.Close: %w", err)
	}
	return nil
}

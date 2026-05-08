package discord

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"runtime/debug"
	"sort"
	"sync"
	"time"

	"github.com/bwmarrin/discordgo"
	"go.uber.org/zap"

	"github.com/supesu/discord-bot/domain/command"
	"github.com/supesu/discord-bot/infrastructure/assert"
)

const (
	maxCommandsPerSync = 100
	minDescriptionLen  = 1
	maxDescriptionLen  = 100
)

//nolint:gochecknoglobals
var nameRe = regexp.MustCompile(`^[a-z0-9_-]{1,32}$`)

type Registry struct {
	mu        sync.RWMutex
	entries   map[string]entry
	logger    *zap.Logger
	timeout   time.Duration
	parentCtx context.Context //nolint:containedctx
	wg        sync.WaitGroup
	closed    bool
}

type entry struct {
	spec    command.Spec
	handler command.Handler
}

func NewRegistry(parent context.Context, logger *zap.Logger, timeout time.Duration) *Registry {
	assert.NotNil(parent, "parent")
	assert.NotNil(logger, "logger")
	assert.True(timeout > 0, "timeout must be positive, got %v", timeout)
	return &Registry{
		entries:   make(map[string]entry),
		logger:    logger.With(zap.String("component", "discord_registry")),
		timeout:   timeout,
		parentCtx: parent,
	}
}

func (r *Registry) Register(spec command.Spec, handler command.Handler) error {
	if !nameRe.MatchString(spec.Name) {
		return fmt.Errorf("invalid name %q (want ^[a-z0-9_-]{1,32}$)", spec.Name)
	}
	if l := len(spec.Description); l < minDescriptionLen || l > maxDescriptionLen {
		return fmt.Errorf("description length must be in [%d,%d], got %d",
			minDescriptionLen, maxDescriptionLen, l)
	}
	if handler == nil {
		return fmt.Errorf("handler is nil for %q", spec.Name)
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.entries[spec.Name]; exists {
		return fmt.Errorf("duplicate command %q", spec.Name)
	}
	r.entries[spec.Name] = entry{spec: spec, handler: handler}
	return nil
}

func (r *Registry) Specs() []command.Spec {
	r.mu.RLock()
	out := make([]command.Spec, 0, len(r.entries))
	for _, e := range r.entries {
		out = append(out, e.spec)
	}
	r.mu.RUnlock()
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func (r *Registry) Sync(ctx context.Context, sess *discordgo.Session, guildID string) error {
	assert.NotNil(sess, "session")
	assert.True(sess.State != nil && sess.State.User != nil,
		"session has no user state; call Open before Sync")

	wire := r.wirePayload()
	appID := sess.State.User.ID
	_, err := sess.ApplicationCommandBulkOverwrite(appID, guildID, wire, discordgo.WithContext(ctx))
	if err != nil {
		return fmt.Errorf("bulk overwrite (guild=%q, n=%d): %w", guildID, len(wire), err)
	}
	r.logger.Info("commands synced",
		zap.String("guild", guildOrGlobal(guildID)),
		zap.Int("count", len(wire)),
	)
	return nil
}

func (r *Registry) wirePayload() []*discordgo.ApplicationCommand {
	specs := r.Specs()
	assert.True(len(specs) <= maxCommandsPerSync,
		"too many commands: %d > %d", len(specs), maxCommandsPerSync)
	wire := make([]*discordgo.ApplicationCommand, 0, len(specs))
	for _, s := range specs {
		wire = append(wire, toApplicationCommand(s))
	}
	return wire
}

func (r *Registry) Dispatch(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.Type != discordgo.InteractionApplicationCommand {
		return
	}

	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		r.logger.Warn("dispatch after shutdown — interaction dropped",
			zap.String("command", i.ApplicationCommandData().Name))
		return
	}
	r.wg.Add(1)
	r.mu.Unlock()
	defer r.wg.Done()

	name := i.ApplicationCommandData().Name
	r.mu.RLock()
	e, ok := r.entries[name]
	r.mu.RUnlock()

	cmdLog := r.logger.With(
		zap.String("command", name),
		zap.String("user", interactionUserID(i)),
		zap.String("guild", i.GuildID),
	)

	if !ok {
		cmdLog.Warn("unknown command")
		respondUnknown(s, i)
		return
	}

	ctx, cancel := context.WithTimeout(r.parentCtx, r.timeout)
	defer cancel()

	result, err := runHandler(ctx, e.handler, i, cmdLog)
	r.respond(s, i, cmdLog, result, err)
}

func (r *Registry) Wait(deadline time.Duration) error {
	r.mu.Lock()
	r.closed = true
	r.mu.Unlock()

	done := make(chan struct{})
	go func() {
		r.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-time.After(deadline):
		return fmt.Errorf("dispatch drain timed out after %s", deadline)
	}
}

func runHandler(
	ctx context.Context,
	h command.Handler,
	i *discordgo.InteractionCreate,
	logger *zap.Logger,
) (result command.Result, err error) {
	defer func() {
		if rec := recover(); rec != nil {
			err = fmt.Errorf("panic: %v", rec)
			logger.Error("handler panicked",
				zap.Any("panic", rec),
				zap.ByteString("stack", debug.Stack()),
			)
		}
	}()

	start := time.Now()
	result, err = h.Execute(ctx, toInvocation(i))
	logger.Debug("handler done",
		zap.Duration("duration", time.Since(start)),
		zap.Bool("ok", err == nil),
	)
	return result, err
}

func (r *Registry) respond(
	s *discordgo.Session,
	i *discordgo.InteractionCreate,
	logger *zap.Logger,
	result command.Result,
	handlerErr error,
) {
	if handlerErr != nil {
		respondError(s, i, logger, handlerErr)
		return
	}
	resp := toInteractionResponse(result)
	if err := s.InteractionRespond(i.Interaction, resp); err != nil {
		logger.Error("failed to send response", zap.Error(err))
	}
}

func respondError(
	s *discordgo.Session,
	i *discordgo.InteractionCreate,
	logger *zap.Logger,
	err error,
) {
	msg := "Something went wrong. Please try again later."
	var ufe *command.UserFacingError
	if errors.As(err, &ufe) {
		msg = ufe.Message
		logger.Info("user-facing error", zap.String("message", ufe.Message))
	} else {
		logger.Error("handler error", zap.Error(err))
	}
	resp := &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: msg,
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	}
	if respErr := s.InteractionRespond(i.Interaction, resp); respErr != nil {
		logger.Error("failed to deliver error response", zap.Error(respErr))
	}
}

func respondUnknown(s *discordgo.Session, i *discordgo.InteractionCreate) {
	_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: "Unknown command. The bot may be redeploying — try again shortly.",
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	})
}

func guildOrGlobal(g string) string {
	if g == "" {
		return "global"
	}
	return g
}

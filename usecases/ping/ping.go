package ping

import (
	"context"
	"fmt"
	"time"

	"github.com/supesu/discord-bot/domain/command"
)

type LatencyProvider interface {
	HeartbeatLatency() time.Duration
}

type UseCase struct {
	latency LatencyProvider
}

func New(latency LatencyProvider) *UseCase {
	return &UseCase{latency: latency}
}

func (u *UseCase) Execute(_ context.Context, _ command.Invocation) (command.Result, error) {
	return command.Result{
		Content: fmt.Sprintf("Pong! Gateway latency: `%s`", u.latency.HeartbeatLatency()),
	}, nil
}

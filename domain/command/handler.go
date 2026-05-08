package command

import "context"

type Handler interface {
	Execute(ctx context.Context, in Invocation) (Result, error)
}

type HandlerFunc func(ctx context.Context, in Invocation) (Result, error)

func (f HandlerFunc) Execute(ctx context.Context, in Invocation) (Result, error) {
	return f(ctx, in)
}

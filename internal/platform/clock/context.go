package clock

import (
	"context"
)

type clockKey struct{}

func Context(ctx context.Context, clock Clock) context.Context {
	return context.WithValue(ctx, clockKey{}, clock)
}

func FromContext(ctx context.Context) Clock {
	if ctx == nil {
		return NewReal()
	}

	clock, ok := ctx.Value(clockKey{}).(Clock)
	if !ok || clock == nil {
		return NewReal()
	}

	return clock
}

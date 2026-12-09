package cmdtool

import (
	"context"
	"io"
)

type inputKey struct{}

type InputFunc func() io.Reader

func Input(ctx context.Context) io.Reader {
	if ctx == nil {
		panic("nil context passed to Input")
	}
	if input, _ := ctx.Value(inputKey{}).(InputFunc); input != nil {
		return input()
	}
	panic("no Input on context")
}

func HasInput(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	input, ok := ctx.Value(inputKey{}).(InputFunc)
	return ok && input != nil
}

func WithInput(ctx context.Context, f InputFunc) context.Context {
	return context.WithValue(ctx, inputKey{}, f)
}

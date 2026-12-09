package cmdtool

import (
	"context"
	"io"
)

type (
	outputKey    struct{}
	errOutputKey struct{}
)

type OutputFunc func() io.Writer

func Output(ctx context.Context) io.Writer {
	if ctx == nil {
		panic("nil context passed to Output")
	}
	if output, _ := ctx.Value(outputKey{}).(OutputFunc); output != nil {
		return output()
	}
	panic("no Output on context")
}

func ErrOutput(ctx context.Context) io.Writer {
	if ctx == nil {
		panic("nil context passed to ErrOutput")
	}
	if output, _ := ctx.Value(errOutputKey{}).(OutputFunc); output != nil {
		return output()
	}
	panic("no ErrOutput on context")
}

func HasOutput(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	output, ok := ctx.Value(outputKey{}).(OutputFunc)
	return ok && output != nil
}

func HasErrOutput(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	output, ok := ctx.Value(errOutputKey{}).(OutputFunc)
	return ok && output != nil
}

func WithOutput(ctx context.Context, f OutputFunc) context.Context {
	return context.WithValue(ctx, outputKey{}, f)
}

func WithErrOutput(ctx context.Context, f OutputFunc) context.Context {
	return context.WithValue(ctx, errOutputKey{}, f)
}

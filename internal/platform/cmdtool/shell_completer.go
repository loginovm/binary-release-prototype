package cmdtool

import (
	"context"
	"io"
)

const (
	ShellBash       = "bash"
	ShellZsh        = "zsh"
	ShellFish       = "fish"
	ShellPowerShell = "powershell"
)

type ShellCompleter interface {
	WriteCompletion(shell string, w io.Writer, includeDesc bool) error
}

func WithShellCompleter(ctx context.Context, c ShellCompleter) context.Context {
	return context.WithValue(ctx, shellCompleterKey{}, c)
}

func ShellCompleterFromContext(ctx context.Context) ShellCompleter {
	c, _ := ctx.Value(shellCompleterKey{}).(ShellCompleter)
	return c
}

type shellCompleterKey struct{}

package cmdtool

import (
	"context"
)

type BindFlagsFunc func(FlagSet)
type RunFunc func(ctx context.Context, args []string) error
type OnParsedFunc func(ContextManager) error
type OnDoneFunc func(ctx context.Context, args []string, runErr error) error

type Runner interface {
	// BindFlags: function listing flags for binding.
	BindFlags(FlagSet)

	// Run: typically the actual work function.
	Run(context.Context, []string) error
}

type ContextManager interface {
	Context() context.Context
	SetContext(context.Context)
}

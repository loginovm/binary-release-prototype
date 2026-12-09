package memmon

import (
	"context"
	"os/exec"
	"time"

	"go.uber.org/zap"

	"github.com/loginovm/binary-release-prototype/internal/platform/cli/logging"
	"github.com/loginovm/binary-release-prototype/internal/platform/zapctx"
)

// memMonitorKey holds the context key used for memory monitor.
type memMonitorKey struct{}

func WithMemMonitor(ctx context.Context, config *logging.Config) context.Context {
	if !config.LogMemory {
		return ctx
	}

	mm := newMemMonitor(
		func() *zap.Logger { return zapctx.Logger(ctx) },
		time.Duration(config.LogMemoryPeriodSec)*time.Second)

	mm.Start(ctx)

	return context.WithValue(ctx, memMonitorKey{}, mm)
}

// AddWatch adds process spawned by command to memory monitoring
func AddWatch(ctx context.Context, command *exec.Cmd, name string) {
	if mm, ok := tryGetMemMonitor(ctx); ok {
		mm.AddWatch(command, name)
	}
}

// tryGetMemMonitor returns memory monitor associated with the given context if exists
func tryGetMemMonitor(ctx context.Context) (*memMonitor, bool) {
	if ctx == nil {
		zapctx.Error(ctx, "nil context passed to tryGetMemMonitor()")
	}
	memMon := ctx.Value(memMonitorKey{})
	if memMon == nil {
		return nil, false
	}
	mm := memMon.(*memMonitor)

	return mm, mm != nil
}

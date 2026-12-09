package logging

import (
	"io"
	"os"

	"go.uber.org/zap/zapcore"

	devpclock "github.com/loginovm/binary-release-prototype/internal/platform/clock"
)

type Option func(options *options)

type options struct {
	outputWriter io.Writer
	errorWriter  io.Writer
	clock        devpclock.Clock
}

type logOptions struct {
	outputWriteSyncer zapcore.WriteSyncer
	errorWriteSyncer  zapcore.WriteSyncer
	clock             zapcore.Clock
}

func WithOutputWriter(w io.Writer) Option {
	return func(o *options) {
		o.outputWriter = w
	}
}

func WithErrorWriter(w io.Writer) Option {
	return func(o *options) {
		o.errorWriter = w
	}
}

func WithClock(clock devpclock.Clock) Option {
	return func(o *options) {
		o.clock = clock
	}
}

func applyOptions(opts ...Option) logOptions {
	var (
		logOpts        options
		appliedLogOpts logOptions
	)

	for _, opt := range opts {
		opt(&logOpts)
	}

	if logOpts.outputWriter == nil {
		logOpts.outputWriter = os.Stdout
	}
	appliedLogOpts.outputWriteSyncer = zapcore.Lock(zapcore.AddSync(logOpts.outputWriter))

	if logOpts.errorWriter == nil {
		logOpts.errorWriter = os.Stderr
	}
	appliedLogOpts.errorWriteSyncer = zapcore.Lock(zapcore.AddSync(logOpts.errorWriter))

	if logOpts.clock != nil {
		appliedLogOpts.clock = devpclock.ToZap(logOpts.clock)
	}

	return appliedLogOpts
}

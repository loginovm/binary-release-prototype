package exec

import (
	"go.uber.org/zap/zapcore"

	"github.com/loginovm/binary-release-prototype/internal/platform/clock"
)

type LoggingExecutorOption func(*LoggingExecutor)

func LoggingWithLogLevel(logLevel zapcore.Level) LoggingExecutorOption {
	return func(le *LoggingExecutor) {
		le.logLevel = logLevel
	}
}

func LoggingWithErrorLogLevel(errorLogLevel zapcore.Level) LoggingExecutorOption {
	return func(le *LoggingExecutor) {
		le.errorLogLevel = errorLogLevel
	}
}

func LoggingWithClock(clock clock.Clock) LoggingExecutorOption {
	return func(le *LoggingExecutor) {
		le.clock = clock
	}
}

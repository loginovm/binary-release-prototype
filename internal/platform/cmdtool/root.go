package cmdtool

import (
	"context"
	"errors"

	"github.com/loginovm/binary-release-prototype/internal/platform/cli/logging"
)

const (
	defaultMemLogPeriodSec = 5
)

// RootAction provides logger in context after parsing flags. Recommended action for root command.
func RootAction() Action {
	return LoggingAction(&logging.Config{})
}

func LoggingAction(config *logging.Config) Action {
	var loggerCleanup loggerCleanupFunc
	config.SyncOnWrite = true

	return Action{
		BindFlags: func(fs FlagSet) {
			fs.BoolVar(&config.Verbose, "verbose", false, "enable additional log messages")
			fs.BoolVar(&config.Silent, "silent", false, "disable log messages")
			fs.BoolVar(&config.NoColor, "no-color", false, "disable log coloring")
			fs.BoolVar(&config.LogMemory, "log-memory", false, "enable memory log")
			fs.IntVar(&config.LogMemoryPeriodSec, "log-memory-period", defaultMemLogPeriodSec, "period in seconds memory log is updated with")
			fs.StringVar(&config.LogFile, "log-file", "", "if specified logs are written to this file instead of stdout")
		},
		OnParsed: func(cm ContextManager) (err error) {
			if loggerCleanup, err = initLogger(cm, config); err != nil {
				return err
			}
			initMemoryLog(cm, config)

			return nil
		},
		OnDone: func(_ context.Context, _ []string, err error) error {
			return errors.Join(err, loggerCleanup())
		},
	}
}

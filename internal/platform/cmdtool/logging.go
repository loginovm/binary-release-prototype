package cmdtool

import (
	"os"

	"github.com/loginovm/binary-release-prototype/internal/platform/cli/logging"
	"github.com/loginovm/binary-release-prototype/internal/platform/zapctx"
)

type loggerCleanupFunc func() error

func initLogger(contextManager ContextManager, config *logging.Config) (loggerCleanupFunc, error) {
	cleanupFunc := func() error { return nil }
	opts := make([]logging.Option, 0, 2) //nolint:mnd // 2 opts
	if config.LogFile != "" {
		f, err := os.Create(config.LogFile)
		if err != nil {
			return nil, err
		}
		opts = append(opts, logging.WithOutputWriter(f))
		opts = append(opts, logging.WithErrorWriter(f))
		cleanupFunc = func() error {
			return f.Close()
		}
	}

	contextManager.SetContext(
		zapctx.WithLogger(
			contextManager.Context(),
			logging.GetLogger(config, opts...),
		),
	)

	return cleanupFunc, nil
}

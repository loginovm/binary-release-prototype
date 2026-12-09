package cmdtool

import (
	"github.com/loginovm/binary-release-prototype/internal/platform/cli/logging"
	"github.com/loginovm/binary-release-prototype/internal/platform/inner/memmon"
)

func initMemoryLog(contextManager ContextManager, config *logging.Config) {
	contextManager.SetContext(
		memmon.WithMemMonitor(
			contextManager.Context(),
			config,
		),
	)
}

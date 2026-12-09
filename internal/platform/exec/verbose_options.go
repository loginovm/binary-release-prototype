package exec

import "github.com/loginovm/binary-release-prototype/internal/platform/clock"

type VerboseExecutorOption func(*VerboseExecutor)

func VerboseWithClock(clock clock.Clock) VerboseExecutorOption {
	return func(ve *VerboseExecutor) {
		ve.clock = clock
	}
}

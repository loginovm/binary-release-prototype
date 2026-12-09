package clock

import (
	"time"

	"go.uber.org/zap/zapcore"
)

type ZapClock struct {
	Clock
}

// ToZap creates [zapcore.Clock]-compatible clock wrapper
// of provided [Clock].
//
// Is useful for tests involving logging.
func ToZap(clock Clock) ZapClock {
	return ZapClock{clock}
}

var _ zapcore.Clock = ZapClock{}

func (c ZapClock) NewTicker(d time.Duration) *time.Ticker {
	t := c.Clock.NewTicker(d)
	return &time.Ticker{C: t.Chan()}
}

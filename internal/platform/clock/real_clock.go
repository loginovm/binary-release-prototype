package clock

import (
	"context"
	"time"

	"github.com/jonboulle/clockwork"
)

type realClock = clockwork.Clock

type RealClock struct {
	realClock
}

func NewReal() RealClock {
	return RealClock{
		clockwork.NewRealClock(),
	}
}

var _ Clock = RealClock{}

func (rc RealClock) NewTicker(d time.Duration) Ticker {
	return rc.realClock.NewTicker(d)
}

func (rc RealClock) NewTimer(d time.Duration) Timer {
	return rc.realClock.NewTimer(d)
}

func (rc RealClock) Tick(d time.Duration) <-chan time.Time {
	return rc.NewTicker(d).Chan()
}

func (RealClock) WithTimeout(ctx context.Context, d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, d)
}

func (RealClock) WithDeadline(ctx context.Context, t time.Time) (context.Context, context.CancelFunc) {
	return context.WithDeadline(ctx, t)
}

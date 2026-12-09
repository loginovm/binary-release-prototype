package clock

import (
	"context"
	"time"

	"github.com/jonboulle/clockwork"
)

var FakeClockStartTime = time.Date(2025, time.January, 9, 10, 20, 0, 0, time.UTC)

type fakeClock = clockwork.FakeClock

type FakeClock struct {
	*fakeClock
	deltaAfterNow time.Duration
}

var _ Clock = &FakeClock{}

// NewFake creates a fake clock.
//
// If no start time option is provided, it is
// initialized with FakeClockStartTime constant.
func NewFake(opts ...FakeClockOption) *FakeClock {
	fc := &FakeClock{}
	fc.applyOptions(opts)
	return fc
}

func (fc *FakeClock) applyOptions(opts []FakeClockOption) {
	for _, opt := range opts {
		opt(fc)
	}

	if fc.fakeClock == nil {
		fc.fakeClock = clockwork.NewFakeClockAt(FakeClockStartTime)
	}
}

func (fc *FakeClock) NewTicker(d time.Duration) Ticker {
	return fc.fakeClock.NewTicker(d)
}

func (fc *FakeClock) NewTimer(d time.Duration) Timer {
	return fc.fakeClock.NewTimer(d)
}

func (fc *FakeClock) Tick(d time.Duration) <-chan time.Time {
	return fc.NewTicker(d).Chan()
}

func (fc *FakeClock) WithTimeout(ctx context.Context, d time.Duration) (context.Context, context.CancelFunc) {
	return clockwork.WithTimeout(ctx, fc.fakeClock, d)
}

func (fc *FakeClock) WithDeadline(ctx context.Context, t time.Time) (context.Context, context.CancelFunc) {
	return clockwork.WithDeadline(ctx, fc.fakeClock, t)
}

func (fc *FakeClock) Now() time.Time {
	now := fc.fakeClock.Now()
	if fc.deltaAfterNow != 0 {
		fc.Advance(fc.deltaAfterNow)
	}
	return now
}

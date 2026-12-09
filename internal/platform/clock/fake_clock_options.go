package clock

import (
	"time"

	"github.com/jonboulle/clockwork"
)

const DefaultFakeClockDelta = 5 * time.Millisecond

type FakeClockOption func(fc *FakeClock)

// WithAdvancingNow is a fake clock constructor option
// which makes each Now() call automatically
// advance time by DefaultFakeClockDelta.
func WithAdvancingNow() FakeClockOption {
	return WithAdvancingNowBy(DefaultFakeClockDelta)
}

// WithAdvancingNowBy is a fake clock constructor option
// which makes each Now() call automatically
// advance time by d.
func WithAdvancingNowBy(d time.Duration) FakeClockOption {
	return func(fc *FakeClock) {
		fc.deltaAfterNow = d
	}
}

// WithStartAt is a fake clock constructor option
// which sets starting time to the provided one.
func WithStartAt(t time.Time) FakeClockOption {
	return func(fc *FakeClock) {
		fc.fakeClock = clockwork.NewFakeClockAt(t)
	}
}

// WithStartAt is a fake clock constructor option
// which sets starting time to the current system time.
func WithStartAtCurrentTime() FakeClockOption {
	return func(fc *FakeClock) {
		fc.fakeClock = clockwork.NewFakeClock()
	}
}

package clock

import (
	"context"
	"time"
)

type Clock interface {
	After(d time.Duration) <-chan time.Time
	NewTicker(d time.Duration) Ticker
	NewTimer(d time.Duration) Timer
	Now() time.Time
	Since(t time.Time) time.Duration
	Sleep(d time.Duration)
	Tick(d time.Duration) <-chan time.Time
	WithTimeout(ctx context.Context, d time.Duration) (context.Context, context.CancelFunc)
	WithDeadline(ctx context.Context, t time.Time) (context.Context, context.CancelFunc)
}

type Ticker = interface {
	Chan() <-chan time.Time
	Reset(d time.Duration)
	Stop()
}

type Timer = interface {
	Chan() <-chan time.Time
	Reset(d time.Duration) bool
	Stop() bool
}

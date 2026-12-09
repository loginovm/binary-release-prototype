package cmdtool

import (
	"github.com/loginovm/binary-release-prototype/internal/platform/consterr"
)

const (
	ErrShowHelp       = consterr.Error("help required")
	ErrPanicRecovered = consterr.Error("panic recovered")
)

type ShowUsageError struct {
	Err error
}

func ShowUsage(err error) ShowUsageError {
	return ShowUsageError{Err: err}
}

func (e ShowUsageError) Error() string {
	return e.Err.Error()
}

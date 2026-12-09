//go:build !(darwin || linux)

package memmon

import (
	"context"
	"errors"
)

var errFuncNotImplemented = errors.New("calculateMemory implementation is not provided for this OS")

func calculateMemory(context.Context, int) (uint64, error) {
	return 0, errFuncNotImplemented
}

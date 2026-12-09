package logging

import (
	"errors"

	"go.uber.org/zap/zapcore"
)

type CoreWithSync struct {
	zapcore.Core
}

func (c CoreWithSync) Write(e zapcore.Entry, f []zapcore.Field) error {
	err := c.Core.Write(e, f)
	syncErr := c.Sync()

	return errors.Join(err, syncErr)
}

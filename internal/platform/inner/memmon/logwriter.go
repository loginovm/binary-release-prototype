package memmon

import (
	"context"
	"io"
	"strings"

	"go.uber.org/zap"

	"github.com/loginovm/binary-release-prototype/internal/platform/zapctx"
)

type logWriter struct {
	logger *zap.Logger
}

func LogWriter(ctx context.Context) io.Writer {
	return &logWriter{
		logger: zapctx.Logger(ctx),
	}
}

func (w *logWriter) Write(b []byte) (int, error) {
	msg := strings.TrimSpace(string(b))
	if len(msg) > 0 {
		w.logger.Info(msg)
	}

	return len(b), nil
}

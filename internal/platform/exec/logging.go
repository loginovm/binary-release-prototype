package exec

import (
	"bytes"
	"os/exec"
	"strings"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/loginovm/binary-release-prototype/internal/platform/clock"
)

const (
	logKeyCommand = "command"
	logKeyStdout  = "stdout"
	logKeyStderr  = "stderr"
	logKeyElapsed = "elapsed_time"

	logMessage = "run command"
)

type LoggingExecutor struct {
	impl          Executor
	logger        *zap.Logger
	clock         clock.Clock
	logLevel      zapcore.Level
	errorLogLevel zapcore.Level
}

func NewLoggingExecutor(
	executor Executor,
	logger *zap.Logger,
	opts ...LoggingExecutorOption,
) *LoggingExecutor {
	le := &LoggingExecutor{
		impl:          executor,
		logger:        logger,
		logLevel:      zapcore.DebugLevel,
		errorLogLevel: zapcore.ErrorLevel,
		clock:         clock.NewReal(),
	}

	le.applyOptions(opts)

	return le
}

func (le *LoggingExecutor) applyOptions(opts []LoggingExecutorOption) {
	for _, opt := range opts {
		opt(le)
	}
}

var _ Executor = &LoggingExecutor{}

func (le *LoggingExecutor) Start(cmd *exec.Cmd) error {
	start := le.clock.Now()

	cmd.Stdout = newPairWriter(cmd.Stdout, &bytes.Buffer{}, start)
	cmd.Stderr = newPairWriter(cmd.Stderr, &bytes.Buffer{}, start)

	return le.impl.Start(cmd)
}

func (le *LoggingExecutor) Wait(cmd *exec.Cmd) error {
	stdoutPairWriter, ok := cmd.Stdout.(*pairWriter)
	if !ok {
		return ErrUnexpectedOutputWriter
	}

	stderrPairWriter, ok := cmd.Stderr.(*pairWriter)
	if !ok {
		return ErrUnexpectedOutputWriter
	}

	defer func() {
		cmd.Stdout = stdoutPairWriter.Original()
		cmd.Stderr = stderrPairWriter.Original()
	}()

	err := le.impl.Wait(cmd)
	elapsed := le.clock.Since(stdoutPairWriter.StartTime())

	le.log(
		cmd,
		err,
		stdoutPairWriter.Buffer().String(),
		stderrPairWriter.Buffer().String(),
		elapsed,
	)

	return err
}

func (le *LoggingExecutor) Run(cmd *exec.Cmd) error {
	start := le.clock.Now()
	var stdoutBuffer bytes.Buffer
	var stderrBuffer bytes.Buffer
	originalStdout := cmd.Stdout
	originalStderr := cmd.Stderr
	cmd.Stdout = newPairWriter(originalStdout, &stdoutBuffer, start)
	cmd.Stderr = newPairWriter(originalStderr, &stderrBuffer, start)
	defer func() {
		cmd.Stdout = originalStdout
		cmd.Stderr = originalStderr
	}()

	err := le.impl.Run(cmd)
	elapsed := le.clock.Since(start)

	le.log(cmd, err, stdoutBuffer.String(), stderrBuffer.String(), elapsed)

	return err
}

func (le *LoggingExecutor) log(
	cmd *exec.Cmd,
	cmdErr error,
	stdout, stderr string,
	elapsed time.Duration,
) {
	fields := []zapcore.Field{
		zap.String(logKeyCommand, strings.Join(cmd.Args, " ")),
		zap.String(logKeyStdout, stdout),
		zap.String(logKeyStderr, stderr),
		zap.Duration(logKeyElapsed, elapsed),
	}

	logLevel := le.logLevel
	if cmdErr != nil {
		logLevel = le.errorLogLevel
		fields = append(fields, zap.Error(cmdErr))
	}

	le.logger.Log(
		logLevel,
		logMessage,
		fields...,
	)
}

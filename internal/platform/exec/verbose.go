package exec

import (
	"bytes"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"

	"github.com/loginovm/binary-release-prototype/internal/platform/clock"
	"github.com/loginovm/binary-release-prototype/internal/platform/consterr"
)

const (
	ErrUnexpectedOutputWriter = consterr.Error("unexpected Stdout/Stderr writer in command. Make sure Start and Wait are called using the same Executor")
)

type VerboseExecutor struct {
	impl   Executor
	output io.Writer
	clock  clock.Clock
}

func NewVerboseExecutor(
	executor Executor,
	output io.Writer,
	opts ...VerboseExecutorOption,
) *VerboseExecutor {
	ve := &VerboseExecutor{
		impl:   executor,
		output: output,
		clock:  clock.NewReal(),
	}

	ve.applyOptions(opts)

	return ve
}

func (ve *VerboseExecutor) applyOptions(opts []VerboseExecutorOption) {
	for _, opt := range opts {
		opt(ve)
	}
}

var _ Executor = &VerboseExecutor{}

func (ve *VerboseExecutor) Start(cmd *exec.Cmd) error {
	start := ve.clock.Now()
	buf := &bytes.Buffer{}
	cmd.Stdout = newPairWriter(cmd.Stdout, buf, start)
	cmd.Stderr = newPairWriter(cmd.Stderr, buf, start)

	return ve.impl.Start(cmd)
}

func (ve *VerboseExecutor) Wait(cmd *exec.Cmd) error {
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

	err := ve.impl.Wait(cmd)
	elapsed := ve.clock.Since(stdoutPairWriter.StartTime())

	ve.log(cmd, stdoutPairWriter.Buffer().String(), elapsed)

	return err
}

func (ve *VerboseExecutor) Run(cmd *exec.Cmd) error {
	start := ve.clock.Now()
	buf := &bytes.Buffer{}
	originalStdout := cmd.Stdout
	originalStderr := cmd.Stderr
	cmd.Stdout = newPairWriter(originalStdout, buf, start)
	cmd.Stderr = newPairWriter(originalStderr, buf, start)
	defer func() {
		cmd.Stdout = originalStdout
		cmd.Stderr = originalStderr
	}()

	err := ve.impl.Run(cmd)
	elapsed := ve.clock.Since(start)

	ve.log(cmd, buf.String(), elapsed)

	return err
}

func (ve *VerboseExecutor) log(cmd *exec.Cmd, output string, elapsed time.Duration) {
	fmt.Fprint(ve.output, formatCommandResult(cmd, output, elapsed))
}

func formatCommandResult(cmd *exec.Cmd, output string, elapsed time.Duration) string {
	cmdline := "(" + strings.Join(cmd.Args, " ") + ")"
	formattedElapsed := "elapsed time: " + elapsed.String()
	return strings.TrimSpace(cmdline+"\n"+output) + "\n" + formattedElapsed + "\n"
}

// pairWriter is an io.MultiWriter wrapper that provides additional features:
//   - "original" writer and additional buffer
//   - pairWriter.Original and pairWriter.Buffer methods to retrieve according writers
//   - Handles the case when original is nil by using io.Discard instead (note that pairWriter.Original will still return nil)
//   - Stores startTime, which is specified in newPairWriter. Exists for convenience
//
// Overall, it shall only be used for Executor implementations - its intended purpose.
type pairWriter struct {
	original  io.Writer
	buf       *bytes.Buffer
	w         io.Writer
	startTime time.Time
}

var _ io.Writer = &pairWriter{}

func newPairWriter(
	w io.Writer,
	buf *bytes.Buffer,
	startTime time.Time,
) *pairWriter {
	if w == nil {
		return &pairWriter{
			original:  w,
			buf:       buf,
			w:         io.MultiWriter(io.Discard, buf),
			startTime: startTime,
		}
	}
	return &pairWriter{
		original:  w,
		buf:       buf,
		w:         io.MultiWriter(w, buf),
		startTime: startTime,
	}
}

func (pw *pairWriter) Write(p []byte) (int, error) {
	return pw.w.Write(p)
}

func (pw *pairWriter) Original() io.Writer {
	return pw.original
}

func (pw *pairWriter) Buffer() *bytes.Buffer {
	return pw.buf
}

func (pw *pairWriter) StartTime() time.Time {
	return pw.startTime
}

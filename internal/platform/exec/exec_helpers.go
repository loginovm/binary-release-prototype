package exec

import (
	"bytes"
	"io"
	"os/exec"
	"strings"
)

func output[W io.Writer, T []byte | string](executor Executor, cmd *exec.Cmd, w W, fn func(W) T) (T, error) {
	cmd.Stdout = w
	cmd.Stderr = io.Discard

	err := executor.Run(cmd)

	return fn(w), err
}

// Output runs the command and returns its stdout.
func Output(executor Executor, cmd *exec.Cmd) ([]byte, error) {
	return output(executor, cmd, &bytes.Buffer{}, (*bytes.Buffer).Bytes)
}

// OutputString is the same as Output, but wraps the return value into string.
func OutputString(executor Executor, cmd *exec.Cmd) (string, error) {
	return output(executor, cmd, &strings.Builder{}, (*strings.Builder).String)
}

func combinedOutput[W io.Writer, T []byte | string](executor Executor, cmd *exec.Cmd, w W, fn func(W) T) (T, error) {
	cmd.Stdout = w
	cmd.Stderr = w

	err := executor.Run(cmd)

	return fn(w), err
}

// CombinedOutput runs the command and returns its combined stdout and stderr.
func CombinedOutput(executor Executor, cmd *exec.Cmd) ([]byte, error) {
	return combinedOutput(executor, cmd, &bytes.Buffer{}, (*bytes.Buffer).Bytes)
}

// CombinedOutputString is the same as CombinedOutput, but wraps return value into string.
func CombinedOutputString(executor Executor, cmd *exec.Cmd) (string, error) {
	return combinedOutput(executor, cmd, &strings.Builder{}, (*strings.Builder).String)
}

func fullOutput[W io.Writer, T []byte | string](executor Executor, cmd *exec.Cmd, o, e W, fn func(W) T) (T, T, error) {
	cmd.Stdout = o
	cmd.Stderr = e

	err := executor.Run(cmd)

	return fn(o), fn(e), err
}

// FullOutput runs the command and returns its stdout and stderr separately.
func FullOutput(executor Executor, cmd *exec.Cmd) ([]byte, []byte, error) {
	return fullOutput(executor, cmd, &bytes.Buffer{}, &bytes.Buffer{}, (*bytes.Buffer).Bytes)
}

// FullOutputString is the same as FullOutput, but wraps return values into string.
func FullOutputString(executor Executor, cmd *exec.Cmd) (string, string, error) {
	return fullOutput(executor, cmd, &strings.Builder{}, &strings.Builder{}, (*strings.Builder).String)
}

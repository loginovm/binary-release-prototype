package exec

import "os/exec"

// Executor is an interface for calling OS commands.
//
// Provides an easier way to mock commands (see examples/).
type Executor interface {
	Run(*exec.Cmd) error
	Start(*exec.Cmd) error
	Wait(*exec.Cmd) error
}

type RealExecutor struct {
}

func (RealExecutor) Run(cmd *exec.Cmd) error {
	return cmd.Run()
}

func (RealExecutor) Start(cmd *exec.Cmd) error {
	return cmd.Start()
}

func (RealExecutor) Wait(cmd *exec.Cmd) error {
	return cmd.Wait()
}

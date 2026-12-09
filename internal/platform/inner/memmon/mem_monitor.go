package memmon

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"syscall"
	"time"

	"go.uber.org/zap"
)

const (
	_1024 = 1024 // 1024 const
)

type getLoggerFunc func() *zap.Logger

// memMonitor intended to be used to diagnose OOM problems which may occur on CI
// it starts goroutine that gather memory consumption with regular intervals
// and outputs it to either stdout or file
// Use AddWatch to add external processes to monitoring
type memMonitor struct {
	commands      sync.Map
	getLogger     getLoggerFunc
	checkInterval time.Duration
}

func newMemMonitor(getLogger getLoggerFunc, checkInterval time.Duration) *memMonitor {
	return &memMonitor{
		getLogger:     getLogger,
		checkInterval: checkInterval,
	}
}

func (mm *memMonitor) AddWatch(c *exec.Cmd, name string) {
	mm.commands.Store(name, c)
}

func (mm *memMonitor) Start(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(mm.checkInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				printMemUsage(ctx, mm)
			case <-ctx.Done():
				return
			}
		}
	}()
}

func printMemUsage(ctx context.Context, mm *memMonitor) {
	log := mm.getLogger()
	if log == nil {
		fmt.Fprintf(os.Stderr, "Logger is not set. Check that it was added to Context")
		return
	}
	log.Info("=== Memory diagnostic output")
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	hostMemMb := bToMb(m.Sys - m.HeapReleased)
	log.Info(fmt.Sprintf("%-10s\t%5d Mb", "Host", hostMemMb))

	totalMb := uint64(0)
	mm.commands.Range(func(name any, c any) bool {
		cmd := c.(*exec.Cmd)
		if cmd.Process != nil && cmd.Process.Pid > 0 {
			pid := cmd.Process.Pid
			alive, err := checkProcAlive(pid)
			if err != nil {
				log.Info(fmt.Sprintf("%s: %v", name, err))
				return true
			}
			if !alive {
				return true
			}
			mem, err := calculateMemory(ctx, pid)
			if err != nil {
				log.Info(fmt.Sprintf("%s: could not get memory usage: %v", name, err))
				return true
			}
			memMb := kbToMb(mem)
			log.Info(fmt.Sprintf("%-10s\t%5d Mb", name, memMb))
			totalMb += memMb
		}
		return true
	})

	log.Info(fmt.Sprintf("%-10s\t%5d Mb\n", "Total", hostMemMb+totalMb))
}

func checkProcAlive(pid int) (bool, error) {
	p, err := os.FindProcess(pid)
	if err != nil {
		return false, err
	}
	// If  sig  is 0, then no signal is sent, but error checking is still per‐
	// formed; this can be used to check for the existence of a process ID  or
	// process group ID.
	err = p.Signal(syscall.Signal(0))
	if err != nil {
		if err.Error() == "os: process already finished" {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

func kbToMb(v uint64) uint64 {
	return v / _1024
}

func bToMb(v uint64) uint64 {
	return v / _1024 / _1024
}

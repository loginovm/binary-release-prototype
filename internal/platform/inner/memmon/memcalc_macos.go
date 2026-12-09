//go:build darwin

package memmon

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
)

func calculateMemory(ctx context.Context, pid int) (uint64, error) {
	cmd := exec.CommandContext(ctx, "ps", "-o", "rss", "-p", strconv.Itoa(pid)) //nolint:gosec // pid is safe
	o, err := cmd.CombinedOutput()
	if err != nil {
		return 0, err
	}
	var size uint64
	_, err = fmt.Sscanf(string(o), " RSS\n%d", &size)
	if err != nil {
		return 0, err
	}

	return size, nil
}

package installer

import (
	"fmt"
	"os"
	"path/filepath"
)

const (
	installLogin = "BIN_INSTALL_LOGIN"
	installToken = "BIN_INSTALL_TOKEN" //nolint:gosec // name of env
)

func getExeDirectory() (string, error) {
	exePath, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("getting executable path: %w", err)
	}

	return filepath.Dir(exePath), nil
}

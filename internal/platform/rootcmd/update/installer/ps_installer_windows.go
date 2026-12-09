//go:build windows

package installer

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"go.uber.org/zap"

	devpexec "github.com/loginovm/binary-release-prototype/internal/platform/exec"
	"github.com/loginovm/binary-release-prototype/internal/platform/fs"
	"github.com/loginovm/binary-release-prototype/internal/platform/rootcmd/update/model"
	"github.com/loginovm/binary-release-prototype/internal/platform/rootcmd/update/usecase"
	"github.com/loginovm/binary-release-prototype/internal/platform/zapctx"
)

type PSInstaller struct {
	executor devpexec.Executor
	fs       fs.FS
}

func NewInstaller(executor devpexec.Executor, fs fs.FS) *PSInstaller {
	return &PSInstaller{
		executor: executor,
		fs:       fs,
	}
}

func (i *PSInstaller) RunInstall(ctx context.Context, installFileData []byte, creds model.Credentials) (err error) {
	curDir, err := getExeDirectory()
	if err != nil {
		return fmt.Errorf("getting current directory: %w", err)
	}

	tmpInstallFilePath := filepath.Join(curDir, usecase.InstallPSScript)
	err = i.fs.WriteFile(tmpInstallFilePath, installFileData, 0644)
	if err != nil {
		return fmt.Errorf("creating temp file: %w", err)
	}

	cmd := exec.Command("powershell.exe", "-ExecutionPolicy", "Bypass", "-File", tmpInstallFilePath, "-b", curDir, "-n")
	cmd.Env = append(os.Environ(),
		fmt.Sprintf("%s=%s", installLogin, creds.Login),
		fmt.Sprintf("%s=%s", installToken, creds.Token))
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	zapctx.Info(ctx, "Installing a new version...")
	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("Executable: %w", err)
	}
	oldExePath := exePath + ".old"

	// we can rename the exe file, but can't delete it
	if err = i.fs.Rename(exePath, oldExePath); err != nil {
		return fmt.Errorf("rename current executable: %w", err)
	}
	defer func() {
		if err == nil {
			return
		}
		if errRestore := i.fs.Rename(oldExePath, exePath); errRestore != nil {
			zapctx.Warn(ctx, "Failed to restore CLI automatically. Rename the backup file manually.",
				zap.Error(errRestore),
				zap.String("backup_path", oldExePath),
				zap.String("target_path", exePath))
			err = errors.Join(err, errRestore)
		}
	}()

	if err = i.executor.Run(cmd); err != nil {
		return fmt.Errorf("running script: %w", err)
	}

	return nil
}

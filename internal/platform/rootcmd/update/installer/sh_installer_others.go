//go:build linux || darwin

package installer

import (
	"context"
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

type SHInstaller struct {
	executor devpexec.Executor
	fs       fs.FS
}

func NewInstaller(executor devpexec.Executor, fs fs.FS) *SHInstaller {
	return &SHInstaller{
		executor: executor,
		fs:       fs,
	}
}

func (i *SHInstaller) RunInstall(ctx context.Context, installFileData []byte, creds model.Credentials) error {
	curDir, err := getExeDirectory()
	if err != nil {
		return fmt.Errorf("getting current directory: %w", err)
	}

	tmpInstallFilePath := filepath.Join(curDir, usecase.InstallSHScript)
	err = i.fs.WriteFile(tmpInstallFilePath, installFileData, 0644)
	if err != nil {
		return fmt.Errorf("creating temp file: %w", err)
	}
	defer func() {
		if err = os.Remove(tmpInstallFilePath); err != nil {
			zapctx.Info(ctx, "Can't remove install file", zap.String("file", tmpInstallFilePath))
		}
	}()

	cmd := exec.CommandContext(ctx, "sh", tmpInstallFilePath, "-b", curDir, "-n", "-f")
	cmd.Env = append(os.Environ(),
		fmt.Sprintf("%s=%s", installLogin, creds.Login),
		fmt.Sprintf("%s=%s", installToken, creds.Token))
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	zapctx.Info(ctx, "Installing a new version...")
	if err = i.executor.Run(cmd); err != nil {
		return fmt.Errorf("running script: %w", err)
	}

	return nil
}

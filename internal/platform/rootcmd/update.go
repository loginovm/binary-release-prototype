package rootcmd

import (
	"context"
	"net/http"
	"os"
	"time"

	"github.com/loginovm/binary-release-prototype/internal/platform/cmdtool"
	"github.com/loginovm/binary-release-prototype/internal/platform/exec"
	"github.com/loginovm/binary-release-prototype/internal/platform/fs"
	"github.com/loginovm/binary-release-prototype/internal/platform/rootcmd/localized"
	"github.com/loginovm/binary-release-prototype/internal/platform/rootcmd/update/credsmanager"
	"github.com/loginovm/binary-release-prototype/internal/platform/rootcmd/update/downloader"
	"github.com/loginovm/binary-release-prototype/internal/platform/rootcmd/update/installer"
	"github.com/loginovm/binary-release-prototype/internal/platform/rootcmd/update/usecase"
	"github.com/loginovm/binary-release-prototype/internal/platform/rootcmd/update/versioninfo"
)

const httpTimeout = 30 * time.Second
const updateCommandName = "update"

func UpdateCMD() cmdtool.Command {
	return LocalizedUpdateCMD(DefaultLanguage)
}

func LocalizedUpdateCMD(lang Language) cmdtool.Command {
	texts := localized.Update(lang)

	return cmdtool.Command{
		Use:    updateCommandName,
		Short:  texts.Short,
		Long:   texts.Long,
		Action: cmdtool.RunAction(&updateRunner{}),
	}
}

type updateRunner struct {
}

func (cmd *updateRunner) BindFlags(_ cmdtool.FlagSet) {
}

func (cmd *updateRunner) Run(ctx context.Context, _ []string) error {
	fileSystem := fs.NewRecommendedReal()
	updater := usecase.NewUpdater(
		downloader.NewHTTPDownloader(http.Client{Timeout: httpTimeout}, DownloadURL),
		versioninfo.NewVersionInfo(Version),
		credsmanager.NewFileCredentialManager(fileSystem, os.Stdin, os.Stdout),
		installer.NewInstaller(exec.RealExecutor{}, fileSystem), os.Stdout,
		requireUserCredentials(),
		UpdateNotice,
	)

	return updater.Update(ctx)
}

package usecase

import (
	"context"
	"errors"
	"fmt"
	"io"
	"runtime"
	"strings"

	"github.com/loginovm/binary-release-prototype/internal/platform/rootcmd/update/model"
	"github.com/loginovm/binary-release-prototype/internal/platform/zapctx"
)

const (
	InstallSHScript = "install.sh"
	InstallPSScript = "install.ps1"
	countAttempts   = 3
)

type Updater struct {
	downloader             Downloader
	versionProvider        VersionProvider
	creds                  CredentialManager
	installer              Installer
	writer                 io.Writer
	requireUserCredentials bool
	updateNotice           string
}

func NewUpdater(
	down Downloader,
	vers VersionProvider,
	creds CredentialManager,
	installer Installer,
	writer io.Writer,
	requireUserCredentials bool,
	updateNotice string,
) *Updater {
	updateNotice = strings.TrimSpace(updateNotice)
	return &Updater{
		downloader:             down,
		versionProvider:        vers,
		creds:                  creds,
		installer:              installer,
		writer:                 writer,
		requireUserCredentials: requireUserCredentials,
		updateNotice:           updateNotice,
	}
}

func (u *Updater) Update(ctx context.Context) error {
	isExistsNewest, err := u.isNewVersionExists(ctx)
	if err != nil {
		return err
	}

	if !isExistsNewest {
		return nil
	}

	return u.downloadAndRunScript(ctx)
}

func (u *Updater) isNewVersionExists(ctx context.Context) (bool, error) {
	i := countAttempts
	var creds model.Credentials
	var err error

	if u.requireUserCredentials {
		creds, err = u.getCredentials(ctx)
		if err != nil {
			return false, err
		}
	}

	for {
		i--
		if u.requireUserCredentials {
			u.downloader.SetCredentials(creds)
		}

		versionInfo, errV := u.versionProvider.GetVersionInfo(ctx, u.downloader)
		if nil == errV {
			var isExists bool
			isExists, errV = versionInfo.CompareVersions()
			if errV != nil {
				return false, errV
			}
			if isExists {
				_, err = fmt.Fprintf(u.writer, "Available a new version: new version=%s, current version=%s\n", versionInfo.Latest, versionInfo.Current)
				if err != nil {
					return false, err
				}

				if u.updateNotice != "" {
					if _, err = fmt.Fprintln(u.writer, u.updateNotice); err != nil {
						return false, err
					}
				}
			} else {
				_, err = fmt.Fprintf(u.writer, "You already have the latest version %s\n", versionInfo.Current)
				if err != nil {
					return false, err
				}
			}

			return isExists, nil
		}

		if !errors.Is(errV, model.ErrInvalidCredentials) || i == 0 {
			return false, errV
		}

		zapctx.Info(ctx, "Invalid credentials")
		creds, errV = u.creds.UpdateCredentials()
		if errV != nil {
			return false, errV
		}
	}
}

func (u *Updater) downloadAndRunScript(ctx context.Context) error {
	scriptName := InstallSHScript
	if runtime.GOOS == "windows" {
		scriptName = InstallPSScript
	}

	var creds model.Credentials
	var err error

	if u.requireUserCredentials {
		creds, err = u.getCredentials(ctx)
		if err != nil {
			return err
		}

		u.downloader.SetCredentials(creds)
	}

	zapctx.Info(ctx, "Downloading install file...")
	data, err := u.downloader.DownloadFile(ctx, scriptName)
	if err != nil {
		return err
	}

	err = u.installer.RunInstall(ctx, data, creds)
	if err != nil {
		return err
	}

	return nil
}

func (u *Updater) getCredentials(ctx context.Context) (model.Credentials, error) {
	creds, err := u.creds.GetCredentials()
	if nil == err {
		return creds, nil
	}

	if !errors.Is(err, model.ErrCredentialsNotExists) {
		return creds, err
	}

	zapctx.Info(ctx, "Credentials file does not exist")
	creds, err = u.creds.UpdateCredentials()
	if err != nil {
		return creds, err
	}

	return creds, nil
}

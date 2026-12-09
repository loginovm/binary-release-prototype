package usecase

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/fatih/color"
)

type UpdateChecker struct {
	downloader             Downloader
	versionInfo            VersionProvider
	creds                  CredentialManager
	dataChecker            DataChecker
	writer                 io.Writer
	appName                string
	requireUserCredentials bool
	noColor                bool
	updateNotice           string
}

func NewUpdateChecker(downloader Downloader, info VersionProvider, creds CredentialManager,
	dataChecker DataChecker, writer io.Writer, appName string, requireUserCredentials,
	noColor bool, updateNotice string) *UpdateChecker {
	updateNotice = strings.TrimSpace(updateNotice)
	return &UpdateChecker{
		downloader:             downloader,
		versionInfo:            info,
		creds:                  creds,
		dataChecker:            dataChecker,
		writer:                 writer,
		appName:                appName,
		requireUserCredentials: requireUserCredentials,
		noColor:                noColor,
		updateNotice:           updateNotice,
	}
}

func (u *UpdateChecker) Check(ctx context.Context) error {
	isNeedCheckUpdate, err := u.dataChecker.CheckNeedUpdate()
	if err != nil {
		return err
	}

	if !isNeedCheckUpdate {
		return nil
	}

	if err = u.check(ctx); err != nil {
		return err
	}

	if err = u.dataChecker.UpdateCheckDate(); err != nil {
		return err
	}

	return nil
}

func (u *UpdateChecker) check(ctx context.Context) error {
	if u.requireUserCredentials {
		creds, err := u.creds.GetCredentials()
		if err != nil {
			return err
		}

		u.downloader.SetCredentials(creds)
	}

	versionInfo, err := u.versionInfo.GetVersionInfo(ctx, u.downloader)
	if err != nil {
		return err
	}

	isExist, err := versionInfo.CompareVersions()
	if err != nil {
		return err
	}

	if isExist {
		msg := fmt.Sprintf("Available a new version: new version=%s, current version=%s\nRun command `%s update` to update to the latest version",
			versionInfo.Latest, versionInfo.Current, u.appName)

		if u.updateNotice != "" {
			msg += "\n" + u.updateNotice
		}
		if !u.noColor {
			msg = color.BlueString(msg)
		}
		_, err = fmt.Fprintln(u.writer, msg)
		if err != nil {
			return err
		}
	}

	return nil
}

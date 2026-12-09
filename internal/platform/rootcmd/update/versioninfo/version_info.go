package versioninfo

import (
	"context"
	"strings"

	"github.com/loginovm/binary-release-prototype/internal/platform/rootcmd/update/model"
	"github.com/loginovm/binary-release-prototype/internal/platform/rootcmd/update/usecase"
)

const (
	latestPath = "latest/version.txt"
)

type VersionInfo struct {
	curVersion string
}

func NewVersionInfo(curVersion string) *VersionInfo {
	return &VersionInfo{
		curVersion: curVersion,
	}
}

func (v *VersionInfo) GetVersionInfo(ctx context.Context, dw usecase.Downloader) (model.VersionInfo, error) {
	latestVersion, err := v.getLatestVersion(ctx, dw)
	if err != nil {
		return model.VersionInfo{}, err
	}

	return model.VersionInfo{
		Current: v.curVersion,
		Latest:  latestVersion,
	}, nil
}

func (v *VersionInfo) getLatestVersion(ctx context.Context, dw usecase.Downloader) (string, error) {
	data, err := dw.DownloadFile(ctx, latestPath)
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(data)), nil
}

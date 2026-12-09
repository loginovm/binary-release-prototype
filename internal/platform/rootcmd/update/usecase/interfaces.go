package usecase

import (
	"context"

	"github.com/loginovm/binary-release-prototype/internal/platform/rootcmd/update/model"
)

type Downloader interface {
	DownloadFile(ctx context.Context, url string) ([]byte, error)
	SetCredentials(creds model.Credentials)
}

type VersionProvider interface {
	GetVersionInfo(ctx context.Context, dw Downloader) (model.VersionInfo, error)
}

type CredentialManager interface {
	GetCredentials() (model.Credentials, error)
	UpdateCredentials() (model.Credentials, error)
}

type Installer interface {
	RunInstall(ctx context.Context, installFile []byte, creds model.Credentials) error
}

type DataChecker interface {
	CheckNeedUpdate() (bool, error)
	UpdateCheckDate() error
}

package downloader

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/loginovm/binary-release-prototype/internal/platform/consterr"
	"github.com/loginovm/binary-release-prototype/internal/platform/rootcmd/update/model"
)

var errReleaserRequired = consterr.Error("The update is enabled, but the command will only work after building using the Releaser library.")

type StatusCodeError struct {
	StatusCode int
}

func (e *StatusCodeError) Error() string {
	return fmt.Sprintf("unexpected status code: %d", e.StatusCode)
}

type HTTPDownloader struct {
	client      http.Client
	creds       model.Credentials
	downloadURL string
}

func NewHTTPDownloader(cl http.Client, downloadURL string) *HTTPDownloader {
	return &HTTPDownloader{
		client:      cl,
		downloadURL: downloadURL,
	}
}

func (d *HTTPDownloader) SetCredentials(creds model.Credentials) {
	d.creds = creds
}

func (d *HTTPDownloader) DownloadFile(ctx context.Context, filePath string) ([]byte, error) {
	if d.downloadURL == "" {
		return nil, errReleaserRequired
	}

	fileURL, err := url.JoinPath(d.downloadURL, filePath)
	if err != nil {
		return nil, fmt.Errorf("join download URL: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fileURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	req.SetBasicAuth(d.creds.Login, d.creds.Token)

	resp, err := d.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("making request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		return nil, model.ErrInvalidCredentials
	}
	if resp.StatusCode != http.StatusOK {
		return nil, &StatusCodeError{resp.StatusCode}
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}

	return data, nil
}

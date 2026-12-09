package credsmanager

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/term"

	"github.com/loginovm/binary-release-prototype/internal/platform/fs"
	"github.com/loginovm/binary-release-prototype/internal/platform/rootcmd/update/model"
)

const (
	credsPath          = ".config/mws/crd" //nolint:gosec // credentials file path
	modeReadWriteOwner = 0600
)

type FileCredentialManager struct {
	fs     fs.FS
	writer io.Writer
	reader io.Reader
}

func NewFileCredentialManager(fs fs.FS, reader io.Reader, writer io.Writer) *FileCredentialManager {
	return &FileCredentialManager{
		fs:     fs,
		writer: writer,
		reader: reader,
	}
}

func (c *FileCredentialManager) GetCredentials() (model.Credentials, error) {
	var creds model.Credentials

	path, err := c.configPath()
	if err != nil {
		return creds, err
	}

	file, err := c.fs.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return creds, model.ErrCredentialsNotExists
		}

		return creds, fmt.Errorf("opening credentials file: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	if !scanner.Scan() {
		if err = scanner.Err(); err != nil {
			return creds, fmt.Errorf("reading login: %w", err)
		}
		return creds, fmt.Errorf("empty credentials file %s err: %w", path, model.ErrCredentialsNotExists)
	}
	creds.Login = strings.TrimSpace(scanner.Text())

	if !scanner.Scan() {
		if err = scanner.Err(); err != nil {
			return creds, fmt.Errorf("reading password: %w", err)
		}
		return creds, fmt.Errorf("missing token in credentials file %s err: %w", path, model.ErrCredentialsNotExists)
	}
	creds.Token = strings.TrimSpace(scanner.Text())

	return creds, nil
}

func (c *FileCredentialManager) UpdateCredentials() (model.Credentials, error) {
	configPath, err := c.configPath()
	if err != nil {
		return model.Credentials{}, err
	}

	if err = c.fs.Remove(configPath); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return model.Credentials{}, fmt.Errorf("removing credentials file: %w", err)
		}
	}

	creds, err := c.askUserCredentials()
	if err != nil {
		return creds, err
	}

	credentials := fmt.Sprintf("%s\n%s", creds.Login, creds.Token)
	err = c.fs.WriteFile(configPath, []byte(credentials), modeReadWriteOwner)
	if err != nil {
		return creds, fmt.Errorf("writing credentials file: %w", err)
	}

	return creds, nil
}

func (c *FileCredentialManager) askUserCredentials() (model.Credentials, error) {
	creds := model.Credentials{}

	_, err := fmt.Fprintf(c.writer, "Enter nexus login: ")
	if err != nil {
		return creds, fmt.Errorf("writing nexus login hint: %w", err)
	}

	var login string
	_, err = fmt.Fscanln(c.reader, &login)
	if err != nil {
		return creds, fmt.Errorf("reading login: %w", err)
	}

	_, err = fmt.Fprintf(c.writer, "Enter nexus token: ")
	if err != nil {
		return creds, fmt.Errorf("writing nexus token hint: %w", err)
	}

	bytePassword, err := term.ReadPassword(int(syscall.Stdin)) //nolint:unconvert //for windows
	if err != nil {
		return creds, fmt.Errorf("reading token: %w", err)
	}

	creds.Login = strings.TrimSpace(login)
	creds.Token = strings.TrimSpace(string(bytePassword))

	return creds, nil
}

func (c *FileCredentialManager) configPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("getting home dir: %w", err)
	}
	path := filepath.Join(homeDir, credsPath)

	return path, nil
}

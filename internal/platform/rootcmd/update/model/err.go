package model

import "github.com/loginovm/binary-release-prototype/internal/platform/consterr"

const (
	ErrCredentialsNotExists = consterr.Error("credentials file does not exist")
	ErrInvalidCredentials   = consterr.Error("invalid credentials")
)

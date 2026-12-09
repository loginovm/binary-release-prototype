// Package os provides a platform-independent interface to operating system
// functionality. It is a wrapper around the standard library [os] package.
package os

import (
	"errors"
	"runtime"

	"github.com/loginovm/binary-release-prototype/internal/platform/env"
)

// UserHomeDir returns the current user's home directory.
//
// It replicates the behavior of [os.UserHomeDir], but uses [env.Env] to read
// environment variables.
func UserHomeDir(e env.Env) (string, error) {
	env, enverr := "HOME", "$HOME"
	switch runtime.GOOS {
	case "windows":
		env, enverr = "USERPROFILE", "%userprofile%"
	case "plan9":
		env, enverr = "home", "$home"
	}
	if v := e.Getenv(env); v != "" {
		return v, nil
	}
	// On some geese the home directory is not always defined.
	switch runtime.GOOS {
	case "android":
		return "/sdcard", nil
	case "ios":
		return "/", nil
	}
	return "", errors.New(enverr + " is not defined") //nolint:err113 // copied from the [os.UserHomeDir]
}

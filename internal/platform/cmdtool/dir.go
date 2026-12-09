package cmdtool

import (
	"fmt"
	"path/filepath"

	"github.com/loginovm/binary-release-prototype/internal/platform/env"
	devpos "github.com/loginovm/binary-release-prototype/internal/platform/os"
)

const (
	XDGConfigHomeEnv = "XDG_CONFIG_HOME"
	XDGStateHomeEnv  = "XDG_STATE_HOME"

	configDir = ".config"
	stateDir  = ".local/state"
)

func ConfigDir(env env.Env, dir string) (string, error) {
	return defaultDir(env, XDGConfigHomeEnv, configDir, dir)
}

func StateDir(env env.Env, dir string) (string, error) {
	return defaultDir(env, XDGStateHomeEnv, stateDir, dir)
}

func defaultDir(env env.Env, envVar, defaultDir, dir string) (string, error) {
	out, ok := env.LookupEnv(envVar)
	if !ok {
		home, err := devpos.UserHomeDir(env)
		if err != nil {
			return "", fmt.Errorf("$%s is not defined: %w", envVar, err)
		}
		out = filepath.Join(home, defaultDir)
	}

	return filepath.Join(out, dir), nil
}

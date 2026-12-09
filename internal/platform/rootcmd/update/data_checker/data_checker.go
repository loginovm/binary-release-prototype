package datachecker

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/loginovm/binary-release-prototype/internal/platform/env"
	"github.com/loginovm/binary-release-prototype/internal/platform/fs"
	devpos "github.com/loginovm/binary-release-prototype/internal/platform/os"
)

const (
	checkInterval  = 24 * time.Hour
	configFileName = "%s_update_check_data.json"
)

type UpdateCheckData struct {
	LastCheck time.Time `json:"lastCheck"`
}

type DataChecker struct {
	fs      fs.FS
	env     env.Env
	now     time.Time
	appName string
}

func NewDataChecker(fs fs.FS, env env.Env, appName string, now time.Time) *DataChecker {
	return &DataChecker{
		fs:      fs,
		env:     env,
		appName: appName,
		now:     now,
	}
}

func (d *DataChecker) CheckNeedUpdate() (bool, error) {
	lastCheck, err := d.loadFromFile()
	if err != nil {
		return false, err
	}

	return d.now.Sub(lastCheck) > checkInterval, nil
}

func (d *DataChecker) UpdateCheckDate() error {
	return d.saveToFile()
}

func (d *DataChecker) loadFromFile() (time.Time, error) {
	data := UpdateCheckData{}

	configPath, err := d.configPath()
	if err != nil {
		return time.Time{}, err
	}

	file, err := fs.ReadFile(d.fs, configPath)
	if err != nil {
		if os.IsNotExist(err) {
			err = d.createConfigDir()
			if err != nil {
				return time.Time{}, err
			}

			return time.Time{}, nil
		}

		return time.Time{}, fmt.Errorf("error reading file: %w", err)
	}

	if err = json.Unmarshal(file, &data); err != nil {
		return time.Time{}, fmt.Errorf("error unmarshalling file: %w", err)
	}

	return data.LastCheck, nil
}

func (d *DataChecker) createConfigDir() error {
	dir, err := d.configDirPath()
	if err != nil {
		return err
	}
	if err = d.fs.MkdirAll(dir, os.ModePerm); err != nil {
		return fmt.Errorf("mkdirall: %w", err)
	}
	return nil
}

func (d *DataChecker) saveToFile() error {
	jsonData, err := json.Marshal(UpdateCheckData{
		LastCheck: d.now,
	})
	if err != nil {
		return fmt.Errorf("error marshalling data: %w", err)
	}

	configPath, err := d.configPath()
	if err != nil {
		return err
	}

	if err = d.fs.WriteFile(configPath, jsonData, os.ModePerm); err != nil {
		return fmt.Errorf("error writing file: %w", err)
	}

	return nil
}

func (d *DataChecker) configPath() (string, error) {
	dir, err := d.configDirPath()
	if err != nil {
		return "", err
	}

	return filepath.Join(dir, fmt.Sprintf(configFileName, d.appName)), nil
}

func (d *DataChecker) configDirPath() (string, error) {
	cfgDir, ok := d.env.LookupEnv("XDG_CONFIG_HOME")
	if !ok {
		homeDir, err := devpos.UserHomeDir(d.env)
		if err != nil {
			return "", fmt.Errorf("getting home dir: %w", err)
		}
		cfgDir = filepath.Join(homeDir, ".config")
	}

	return filepath.Join(cfgDir, fmt.Sprintf("%s/inner", d.appName)), nil
}

package model

import (
	"fmt"
	"strings"

	"github.com/blang/semver"
)

type VersionInfo struct {
	Current string
	Latest  string
}

func (v VersionInfo) CompareVersions() (bool, error) {
	cv, errCv := semver.Parse(strings.TrimPrefix(v.Current, "v"))
	lv, errLv := semver.Parse(strings.TrimPrefix(v.Latest, "v"))

	if errCv != nil {
		return false, fmt.Errorf("parsing current version: %w", errCv)
	}
	if errLv != nil {
		return false, fmt.Errorf("parsing latest version: %w", errLv)
	}

	return cv.LT(lv), nil
}

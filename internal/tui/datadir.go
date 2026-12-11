package tui

import (
	"errors"
	"os"
	"path/filepath"
)

// dataDir is the folder of the per-device state. It is the one place that knows the path until the core
// provides it; QARGUS_DATA_DIR overrides it.
func dataDir() (string, error) {
	if dir := os.Getenv("QARGUS_DATA_DIR"); dir != "" {
		return dir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", errors.New("no home folder for the settings: " + err.Error())
	}
	return filepath.Join(home, ".qatlas", "argus"), nil
}

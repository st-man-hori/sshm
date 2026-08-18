package main

import (
	"os"
	"path/filepath"
)

// configPath resolves ~/.ssh/config, honoring SSHM_CONFIG for tests and
// for users who keep their config elsewhere.
func configPath() (string, error) {
	if p := os.Getenv("SSHM_CONFIG"); p != "" {
		return p, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".ssh", "config"), nil
}

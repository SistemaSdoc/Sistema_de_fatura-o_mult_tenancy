//go:build linux

package main

import (
	"os"
	"path/filepath"
)

func agentConfigDir() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(dir, "faturaja-agent"), nil
}

func validateAgentConfigDir() error {
	_, err := agentConfigDir()
	return err
}

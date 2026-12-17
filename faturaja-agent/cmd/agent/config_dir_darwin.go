//go:build darwin

package main

import (
	"fmt"
	"path/filepath"
)

const macOSAgentConfigDir = "/Library/Application Support/FaturaJa/Agent"

func agentConfigDir() (string, error) {
	dir := filepath.Clean(macOSAgentConfigDir)

	if !filepath.IsAbs(dir) {
		return "", fmt.Errorf("directório de configuração macOS inválido: %s", dir)
	}

	return dir, nil
}

func validateAgentConfigDir() error {
	_, err := agentConfigDir()
	return err
}

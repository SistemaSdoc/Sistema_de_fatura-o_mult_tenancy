//go:build windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func agentConfigDir() (string, error) {
	programData := os.Getenv("ProgramData")
	if programData == "" {
		programData = `C:\ProgramData`
	}

	return filepath.Join(programData, "FaturaJa", "Agent"), nil
}

func validateAgentConfigDir() error {
	dir, err := agentConfigDir()
	if err != nil {
		return err
	}

	if !filepath.IsAbs(dir) {
		return fmt.Errorf("directório de configuração Windows inválido: %s", dir)
	}

	return nil
}

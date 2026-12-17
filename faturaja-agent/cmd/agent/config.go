package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

type agentConfig struct {
	APIBaseURL string `json:"api_base_url"`
}

func configPath() (string, error) {
	dir, err := agentConfigDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(dir, "config.json"), nil
}

func validateAPIBaseURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)

	parsed, err := url.ParseRequestURI(raw)
	if err != nil {
		return "", fmt.Errorf("endereço da API inválido: %w", err)
	}

	if (parsed.Scheme != "http" && parsed.Scheme != "https") ||
		parsed.Host == "" {
		return "", fmt.Errorf("a API deve usar um endereço HTTP ou HTTPS válido")
	}

	if parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", fmt.Errorf("o endereço da API não pode conter credenciais, parâmetros ou fragmentos")
	}

	return strings.TrimRight(raw, "/"), nil
}

func saveAgentConfig(config agentConfig) error {
	baseURL, err := validateAPIBaseURL(config.APIBaseURL)
	if err != nil {
		return err
	}

	config.APIBaseURL = baseURL

	path, err := configPath()
	if err != nil {
		return err
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("criação da pasta de configuração: %w", err)
	}

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("serialização da configuração: %w", err)
	}

	tmp, err := os.CreateTemp(dir, ".config-*.tmp")
	if err != nil {
		return fmt.Errorf("criação do ficheiro temporário: %w", err)
	}

	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	if err := tmp.Chmod(0600); err != nil {
		_ = tmp.Close()
		return err
	}

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}

	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}

	if err := tmp.Close(); err != nil {
		return err
	}

	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("substituição da configuração: %w", err)
	}

	return nil
}

func loadAgentConfig() (agentConfig, error) {
	path, err := configPath()
	if err != nil {
		return agentConfig{}, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return agentConfig{}, err
	}

	var config agentConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return agentConfig{}, fmt.Errorf("configuração local inválida: %w", err)
	}

	config.APIBaseURL, err = validateAPIBaseURL(config.APIBaseURL)
	if err != nil {
		return agentConfig{}, err
	}

	return config, nil
}

func resolveAPIBaseURL() (string, error) {
	// Mantém compatibilidade com os serviços já configurados por ambiente.
	if envURL := strings.TrimSpace(os.Getenv("FJ_API_URL")); envURL != "" {
		return validateAPIBaseURL(envURL)
	}

	config, err := loadAgentConfig()
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("API não configurada: execute primeiro o comando de emparelhamento")
		}
		return "", err
	}

	return config.APIBaseURL, nil
}

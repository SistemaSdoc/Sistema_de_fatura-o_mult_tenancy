package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateAPIBaseURL(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "HTTPS válido",
			input: "https://app.factura-ja.ao/",
			want:  "https://app.factura-ja.ao",
		},
		{
			name:  "HTTP válido",
			input: "http://localhost:8000",
			want:  "http://localhost:8000",
		},
		{
			name:    "URL vazia",
			input:   "",
			wantErr: true,
		},
		{
			name:    "Sem esquema",
			input:   "app.factura-ja.ao",
			wantErr: true,
		},
		{
			name:    "Esquema inválido",
			input:   "ftp://app.factura-ja.ao",
			wantErr: true,
		},
		{
			name:    "Sem host",
			input:   "https://",
			wantErr: true,
		},
		{
			name:    "Com credenciais",
			input:   "https://user:pass@example.com",
			wantErr: true,
		},
		{
			name:    "Com query string",
			input:   "https://example.com?token=abc",
			wantErr: true,
		},
		{
			name:    "Com fragmento",
			input:   "https://example.com#section",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := validateAPIBaseURL(tt.input)

			if tt.wantErr {
				if err == nil {
					t.Fatal("esperava erro")
				}
				return
			}

			if err != nil {
				t.Fatalf("não esperava erro: %v", err)
			}

			if got != tt.want {
				t.Fatalf("resultado = %q; esperado %q", got, tt.want)
			}
		})
	}
}

func TestSaveAndLoadAgentConfig(t *testing.T) {
	configDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configDir)

	want := agentConfig{
		APIBaseURL: "https://app.factura-ja.ao/",
	}

	if err := saveAgentConfig(want); err != nil {
		t.Fatalf("saveAgentConfig: %v", err)
	}

	got, err := loadAgentConfig()
	if err != nil {
		t.Fatalf("loadAgentConfig: %v", err)
	}

	if got.APIBaseURL != "https://app.factura-ja.ao" {
		t.Fatalf("APIBaseURL = %q", got.APIBaseURL)
	}

	path := filepath.Join(configDir, "faturaja-agent", "config.json")

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat config: %v", err)
	}

	if info.Mode().Perm() != 0600 {
		t.Fatalf("permissões = %o; esperado 600", info.Mode().Perm())
	}
}

func TestLoadAgentConfigMissingFile(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	_, err := loadAgentConfig()
	if !os.IsNotExist(err) {
		t.Fatalf("esperava ficheiro inexistente; obtive %v", err)
	}
}

func TestSaveAgentConfigRejectsInvalidURL(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	err := saveAgentConfig(agentConfig{
		APIBaseURL: "ftp://example.com",
	})

	if err == nil {
		t.Fatal("esperava rejeição de URL inválida")
	}
}

func TestResolveAPIBaseURLPrefersEnvironment(t *testing.T) {
	configDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configDir)

	if err := saveAgentConfig(agentConfig{
		APIBaseURL: "https://config.example.com",
	}); err != nil {
		t.Fatalf("saveAgentConfig: %v", err)
	}

	t.Setenv("FJ_API_URL", "https://environment.example.com")

	got, err := resolveAPIBaseURL()
	if err != nil {
		t.Fatalf("resolveAPIBaseURL: %v", err)
	}

	if got != "https://environment.example.com" {
		t.Fatalf("URL = %q; deveria respeitar FJ_API_URL", got)
	}
}

func TestResolveAPIBaseURLUsesSavedConfig(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("FJ_API_URL", "")

	if err := saveAgentConfig(agentConfig{
		APIBaseURL: "https://app.factura-ja.ao",
	}); err != nil {
		t.Fatalf("saveAgentConfig: %v", err)
	}

	got, err := resolveAPIBaseURL()
	if err != nil {
		t.Fatalf("resolveAPIBaseURL: %v", err)
	}

	if got != "https://app.factura-ja.ao" {
		t.Fatalf("URL inesperada: %q", got)
	}
}

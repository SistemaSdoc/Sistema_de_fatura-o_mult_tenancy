package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"faturaja-agent/internal/api"
)

func TestAuthGateBlockAndUnblock(t *testing.T) {
	gate := &authGate{}

	if gate.Blocked() {
		t.Fatal("gate deveria iniciar desbloqueado")
	}

	gate.Block()
	if !gate.Blocked() {
		t.Fatal("gate deveria ficar bloqueado")
	}

	gate.Unblock()
	if gate.Blocked() {
		t.Fatal("gate deveria ficar desbloqueado")
	}
}

func TestSaveAndLoadPrinters(t *testing.T) {
	configDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configDir)

	want := []api.ConfiguredPrinter{
		{
			ID:        "printer-001",
			Name:      "Epson TM-T88IV",
			Queue:     "Epson_TM-T88IV_Raw",
			Type:      "termica",
			IsDefault: true,
		},
	}

	if err := savePrinters(want); err != nil {
		t.Fatalf("savePrinters: %v", err)
	}

	got, err := loadPrinters()
	if err != nil {
		t.Fatalf("loadPrinters: %v", err)
	}

	if len(got) != 1 {
		t.Fatalf("esperava 1 impressora; obtive %d", len(got))
	}

	if got[0] != want[0] {
		t.Fatalf("inventário diferente: got %+v; want %+v", got[0], want[0])
	}

	path := filepath.Join(configDir, "faturaja-agent", "printers.json")
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat inventário: %v", err)
	}

	if info.Mode().Perm() != 0600 {
		t.Fatalf("permissões = %o; esperado 600", info.Mode().Perm())
	}
}

func TestLoadPrintersMissingFile(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	_, err := loadPrinters()
	if !os.IsNotExist(err) {
		t.Fatalf("esperava ficheiro inexistente; obtive %v", err)
	}
}

func TestWaitContextStopsOnCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	start := time.Now()
	if waitContext(ctx, time.Minute) {
		t.Fatal("waitContext deveria terminar com false após cancelamento")
	}

	if time.Since(start) > time.Second {
		t.Fatal("cancelamento demorou demasiado")
	}
}

func TestWaitContextCompletesNormally(t *testing.T) {
	ctx := context.Background()

	if !waitContext(ctx, time.Millisecond) {
		t.Fatal("espera normal deveria terminar com true")
	}
}

func TestSaveAndLoadCredential(t *testing.T) {
	configDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configDir)

	want := "test-agent-credential-123"

	if err := saveCredential(want); err != nil {
		t.Fatalf("saveCredential: %v", err)
	}

	got, err := loadCredential()
	if err != nil {
		t.Fatalf("loadCredential: %v", err)
	}
	if got != want {
		t.Fatalf("credencial = %q; esperado %q", got, want)
	}

	path := filepath.Join(configDir, "faturaja-agent", "credential")
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat credencial: %v", err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("permissões = %o; esperado 600", info.Mode().Perm())
	}
}

func TestSaveCredentialRejectsEmptyToken(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	if err := saveCredential("  "); err == nil {
		t.Fatal("esperava erro para credencial vazia")
	}
}

func TestValidateHeartbeatBlocksAndRecovers(t *testing.T) {
	gate := &authGate{}

	err401 := &api.APIError{StatusCode: 401, Message: "unauthorized"}
	err403 := &api.APIError{StatusCode: 403, Message: "forbidden"}

	for _, authErr := range []error{err401, err403} {
		err := validateHeartbeat(gate, func() error {
			return authErr
		})
		if err == nil {
			t.Fatal("esperava erro de autenticação")
		}
		if !gate.Blocked() {
			t.Fatal("gate deveria bloquear após 401/403")
		}
	}

	err := validateHeartbeat(gate, func() error {
		return nil
	})
	if err != nil {
		t.Fatalf("heartbeat válido devolveu erro: %v", err)
	}
	if gate.Blocked() {
		t.Fatal("gate deveria desbloquear após autenticação restabelecida")
	}
}

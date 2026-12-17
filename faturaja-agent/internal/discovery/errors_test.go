//go:build linux

package discovery

import (
	"errors"
	"os"
	"testing"
)

func TestIsRetryable(t *testing.T) {
	if IsRetryable(nil) {
		t.Fatal("nil não deve ser recuperável")
	}

	if IsRetryable(errors.New("erro permanente")) {
		t.Fatal("erro comum não deve ser recuperável")
	}

	wrapped := retryableError(errors.New("falha temporária"))
	if !IsRetryable(wrapped) {
		t.Fatal("erro tipado deveria ser recuperável")
	}

	if !IsRetryable(errors.Join(errors.New("contexto"), wrapped)) {
		t.Fatal("erro tipado encapsulado deveria continuar recuperável")
	}
}

func TestDiscoverUSBDevicesMissingRootIsRetryable(t *testing.T) {
	root := t.TempDir() + "/sys-usb-inexistente"

	_, err := discoverUSBDevices(root)
	if err == nil {
		t.Fatal("esperava erro para directório inexistente")
	}

	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("esperava erro de directório inexistente, recebido: %v", err)
	}

	if !IsRetryable(err) {
		t.Fatalf("erro de leitura do sysfs deveria ser recuperável: %v", err)
	}
}

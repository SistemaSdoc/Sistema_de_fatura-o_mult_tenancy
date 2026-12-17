package discovery

import (
	"strings"
	"testing"
)

func TestParseWindowsPrinters(t *testing.T) {
	input := `[
		{
			"Name":"Epson TM-T88",
			"PortName":"USB001",
			"PrinterStatus":3,
			"WorkOffline":false,
			"Default":true,
			"Network":false,
			"Local":true
		},
		{
			"Name":"Impressora Rede",
			"PortName":"IP_192.168.1.100",
			"PrinterStatus":7,
			"WorkOffline":true,
			"Default":false,
			"Network":true,
			"Local":false
		}
	]`

	printers, err := parseWindowsPrinters([]byte(input))
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	if len(printers) != 2 {
		t.Fatalf("esperadas 2 impressoras, recebidas %d", len(printers))
	}

	if printers[0].ConnectionType != "usb" {
		t.Errorf("esperado usb, recebido %q", printers[0].ConnectionType)
	}

	if printers[1].ConnectionType != "network" {
		t.Errorf("esperado network, recebido %q", printers[1].ConnectionType)
	}

	if printers[0].QueueStatus != "idle" || !printers[0].Enabled {
		t.Errorf("estado USB inesperado: %+v", printers[0])
	}

	if printers[1].QueueStatus != "offline" || printers[1].Enabled {
		t.Errorf("estado de rede inesperado: %+v", printers[1])
	}

	if printers[0].PhysicalDeviceID == "" || printers[1].PhysicalDeviceID == "" {
		t.Error("identificador físico não foi gerado")
	}

	if !strings.HasPrefix(printers[0].URI, "windows://spooler/") {
		t.Errorf("URI Windows inesperada: %q", printers[0].URI)
	}
}

func TestParseWindowsPrintersEmpty(t *testing.T) {
	printers, err := parseWindowsPrinters(nil)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if len(printers) != 0 {
		t.Fatalf("esperadas 0 impressoras, recebidas %d", len(printers))
	}
}

func TestParseWindowsPrinterSingleObject(t *testing.T) {
	input := `{
		"Name":"Epson Individual",
		"PortName":"USB001",
		"PrinterStatus":3,
		"WorkOffline":false,
		"Default":true,
		"Network":false,
		"Local":true
	}`

	printers, err := parseWindowsPrinters([]byte(input))
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	if len(printers) != 1 {
		t.Fatalf("esperada 1 impressora, recebidas %d", len(printers))
	}

	if !printers[0].IsDefault {
		t.Error("a impressora predefinida não foi identificada")
	}
}

func TestParseWindowsPrintersInvalidJSON(t *testing.T) {
	_, err := parseWindowsPrinters([]byte(`{invalid}`))
	if err == nil {
		t.Fatal("esperava erro para JSON inválido")
	}
}

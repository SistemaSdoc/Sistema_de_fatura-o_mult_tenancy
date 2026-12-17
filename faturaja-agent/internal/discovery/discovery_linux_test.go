//go:build linux

package discovery

import "testing"

func TestParseDeviceURIs(t *testing.T) {
	input := `device for Epson_TM-T88IV_Raw: usb://EPSON/TM-T88IV?serial=J4FF078735
device for POS-80: usb://Printer/POS-80?serial=42A954783430
device for Rede: socket://192.168.1.100:9100
`

	devices, err := parseDeviceURIs(input)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	tests := map[string]string{
		"Epson_TM-T88IV_Raw": "usb://EPSON/TM-T88IV?serial=J4FF078735",
		"POS-80":             "usb://Printer/POS-80?serial=42A954783430",
		"Rede":               "socket://192.168.1.100:9100",
	}

	for name, expectedURI := range tests {
		if got := devices[name]; got != expectedURI {
			t.Errorf("%s: esperado %q, recebido %q", name, expectedURI, got)
		}
	}
}

func TestParseQueues(t *testing.T) {
	devices := map[string]string{
		"POS-80": "usb://Printer/POS-80?serial=42A954783430",
	}

	printers, err := parseQueues("POS-80\nFila-Sem-URI\n", devices)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	if len(printers) != 2 {
		t.Fatalf("esperadas 2 filas, recebidas %d", len(printers))
	}

	if printers[0].URI == "" {
		t.Error("a URI da POS-80 não foi associada")
	}

	if printers[0].ConnectionType != "usb" {
		t.Errorf("esperado usb, recebido %q", printers[0].ConnectionType)
	}

	if printers[1].ConnectionType != "unknown" {
		t.Errorf("esperado unknown, recebido %q", printers[1].ConnectionType)
	}
}

func TestConnectionType(t *testing.T) {
	tests := []struct {
		uri      string
		expected string
	}{
		{"usb://Printer/POS-80", "usb"},
		{"socket://192.168.1.100:9100", "network"},
		{"ipp://192.168.1.100/ipp/print", "network"},
		{"ipps://printer.local/ipp/print", "network"},
		{"lpd://192.168.1.100/queue", "network"},
		{"", "unknown"},
	}

	for _, test := range tests {
		if got := connectionType(test.uri); got != test.expected {
			t.Errorf("connectionType(%q): esperado %q, recebido %q",
				test.uri, test.expected, got)
		}
	}
}

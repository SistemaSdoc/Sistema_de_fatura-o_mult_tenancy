package api

import (
	"testing"

	"faturaja-agent/internal/discovery"
)

func TestMapPrintersPreservesDefault(t *testing.T) {
	discovered := []discovery.Printer{
		{
			Name:               "Epson Principal",
			ConnectionType:     "usb",
			URI:                "windows://spooler/Epson",
			DeviceReachability: "unknown",
			IsDefault:          true,
		},
	}

	result := MapPrinters(discovered)

	if len(result) != 1 {
		t.Fatalf("esperada 1 impressora, recebidas %d", len(result))
	}

	if !result[0].IsDefault {
		t.Error("is_default deveria ser true")
	}
}

package api

import (
	"testing"

	"faturaja-agent/internal/discovery"
)

func TestMapPrintersPreservesAllDiscoveryFields(t *testing.T) {
	discovered := []discovery.Printer{
		{
			Name:               "Epson Principal",
			URI:                "usb://EPSON/TM-T88",
			ConnectionType:     "usb",
			Source:             "cups",
			QueueStatus:        "idle",
			Enabled:            true,
			Accepting:          true,
			StatusMessage:      "Printer is ready",
			DeviceReachability: "present",
			PhysicalDeviceID:   "dev_123456789",
			IsDefault:          true,
		},
	}

	result := MapPrinters(discovered)

	if len(result) != 1 {
		t.Fatalf("esperada 1 impressora, recebidas %d", len(result))
	}

	got := result[0]

	if got.Name != "Epson Principal" {
		t.Errorf("name: esperado %q, recebido %q", "Epson Principal", got.Name)
	}
	if got.Queue != "Epson Principal" {
		t.Errorf("queue: esperado %q, recebido %q", "Epson Principal", got.Queue)
	}
	if got.Type != "usb" {
		t.Errorf("type: esperado %q, recebido %q", "usb", got.Type)
	}
	if got.URI != "usb://EPSON/TM-T88" {
		t.Errorf("uri inesperada: %q", got.URI)
	}
	if got.Status != "present" {
		t.Errorf("status inesperado: %q", got.Status)
	}
	if !got.IsDefault {
		t.Error("is_default deveria ser true")
	}
	if got.Source != "cups" {
		t.Errorf("source inesperado: %q", got.Source)
	}
	if got.QueueStatus != "idle" {
		t.Errorf("queue_status inesperado: %q", got.QueueStatus)
	}
	if !got.Enabled {
		t.Error("enabled deveria ser true")
	}
	if !got.Accepting {
		t.Error("accepting deveria ser true")
	}
	if got.StatusMessage != "Printer is ready" {
		t.Errorf("status_message inesperado: %q", got.StatusMessage)
	}
	if got.DeviceReachability != "present" {
		t.Errorf("device_reachability inesperado: %q", got.DeviceReachability)
	}
	if got.PhysicalDeviceID != "dev_123456789" {
		t.Errorf("physical_device_id inesperado: %q", got.PhysicalDeviceID)
	}
}

func TestMapPrintersPreservesNegativeStates(t *testing.T) {
	discovered := []discovery.Printer{
		{
			Name:               "Impressora Offline",
			ConnectionType:     "network",
			QueueStatus:        "offline",
			Enabled:            false,
			Accepting:          false,
			DeviceReachability: "unreachable",
			IsDefault:          false,
		},
	}

	result := MapPrinters(discovered)

	if len(result) != 1 {
		t.Fatalf("esperada 1 impressora, recebidas %d", len(result))
	}

	got := result[0]

	if got.Enabled {
		t.Error("enabled não deveria ser true")
	}
	if got.Accepting {
		t.Error("accepting não deveria ser true")
	}
	if got.IsDefault {
		t.Error("is_default não deveria ser true")
	}
	if got.Status != "unreachable" {
		t.Errorf("status inesperado: %q", got.Status)
	}
	if got.DeviceReachability != "unreachable" {
		t.Errorf("device_reachability inesperado: %q", got.DeviceReachability)
	}
}

func TestMapPrintersEmptyInput(t *testing.T) {
	result := MapPrinters(nil)

	if len(result) != 0 {
		t.Errorf("esperada lista vazia, recebidos %d elementos", len(result))
	}
}

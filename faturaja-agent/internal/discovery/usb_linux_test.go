//go:build linux

package discovery

import (
	"os"
	"path/filepath"
	"testing"
)

func createUSBTestDevice(t *testing.T, root, name, vendor, product, serial string) {
	t.Helper()

	devicePath := filepath.Join(root, name)

	if err := os.MkdirAll(devicePath, 0755); err != nil {
		t.Fatal(err)
	}

	attributes := map[string]string{
		"idVendor":     vendor,
		"idProduct":    product,
		"serial":       serial,
		"product":      "TM-T88IV",
		"manufacturer": "EPSON",
	}

	for attribute, value := range attributes {
		if err := os.WriteFile(
			filepath.Join(devicePath, attribute),
			[]byte(value),
			0644,
		); err != nil {
			t.Fatal(err)
		}
	}
}

func TestDiscoverUSBDevices(t *testing.T) {
	root := t.TempDir()

	createUSBTestDevice(
		t,
		root,
		"2-6",
		"04b8",
		"0202",
		"J4FF078735",
	)

	devices, err := discoverUSBDevices(root)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	if len(devices) != 1 {
		t.Fatalf("esperado 1 dispositivo, obtidos %d", len(devices))
	}

	device := devices[0]

	if device.VendorID != "04b8" {
		t.Errorf("VID inesperado: %s", device.VendorID)
	}

	if device.ProductID != "0202" {
		t.Errorf("PID inesperado: %s", device.ProductID)
	}

	if device.Serial != "J4FF078735" {
		t.Errorf("número de série inesperado: %s", device.Serial)
	}
}

func TestMatchUSBDevice(t *testing.T) {
	devices := []usbDevice{
		{
			VendorID:  "04b8",
			ProductID: "0202",
			Serial:    "J4FF078735",
		},
	}

	tests := []struct {
		name     string
		uri      string
		expected string
	}{
		{
			name:     "Epson conectada",
			uri:      "usb://EPSON/TM-T88IV?serial=J4FF078735",
			expected: "present",
		},
		{
			name:     "POS-80 desconectada",
			uri:      "usb://Printer/POS-80?serial=42A954783430",
			expected: "absent",
		},
		{
			name:     "URI sem número de série",
			uri:      "usb://Printer/Unknown",
			expected: "unknown",
		},
		{
			name:     "URI inválida",
			uri:      "invalid-uri",
			expected: "unknown",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := matchUSBDevice(test.uri, devices)

			if result != test.expected {
				t.Errorf("esperado %s, obtido %s", test.expected, result)
			}
		})
	}
}

func TestMatchUSBDeviceDuplicateSerial(t *testing.T) {
	devices := []usbDevice{
		{Serial: "J4FF078735"},
		{Serial: "J4FF078735"},
	}

	result := matchUSBDevice(
		"usb://EPSON/TM-T88IV?serial=J4FF078735",
		devices,
	)

	if result != "unknown" {
		t.Errorf("esperado unknown para série duplicada, obtido %s", result)
	}
}

func TestDiscoverUSBDevicesFollowsSymlinks(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(t.TempDir(), "physical-device")

	createUSBTestDevice(
		t,
		filepath.Dir(target),
		filepath.Base(target),
		"04b8",
		"0202",
		"J4FF078735",
	)

	link := filepath.Join(root, "2-6")

	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}

	devices, err := discoverUSBDevices(root)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	if len(devices) != 1 {
		t.Fatalf("esperado 1 dispositivo através do link, obtidos %d", len(devices))
	}

	if devices[0].Serial != "J4FF078735" {
		t.Errorf("série inesperada: %s", devices[0].Serial)
	}
}

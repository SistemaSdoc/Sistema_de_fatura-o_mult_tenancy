//go:build linux

package discovery

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

type usbDevice struct {
	Name         string
	VendorID     string
	ProductID    string
	Manufacturer string
	Product      string
	Serial       string
}

// discoverUSBDevices consulta directamente o sysfs do Linux.
func discoverUSBDevices(root string) ([]usbDevice, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, retryableError(
			fmt.Errorf("não foi possível consultar dispositivos USB: %w", err),
		)
	}

	var devices []usbDevice

	for _, entry := range entries {
		devicePath := filepath.Join(root, entry.Name())

		// Os dispositivos em /sys/bus/usb/devices são frequentemente
		// links simbólicos. os.Stat segue o link e verifica o destino.
		info, err := os.Stat(devicePath)
		if err != nil {
			continue
		}

		if !info.IsDir() {
			continue
		}

		vendorID, err := readUSBAttribute(devicePath, "idVendor")
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, retryableError(
				fmt.Errorf("não foi possível ler idVendor de %s: %w", entry.Name(), err),
			)
		}

		if vendorID == "" {
			continue
		}

		productID, err := readUSBAttribute(devicePath, "idProduct")
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, retryableError(
				fmt.Errorf("não foi possível ler idProduct de %s: %w", entry.Name(), err),
			)
		}

		device := usbDevice{
			Name:      entry.Name(),
			VendorID:  vendorID,
			ProductID: productID,
		}

		device.Manufacturer, _ = readUSBAttribute(devicePath, "manufacturer")
		device.Product, _ = readUSBAttribute(devicePath, "product")
		device.Serial, _ = readUSBAttribute(devicePath, "serial")

		devices = append(devices, device)
	}

	return devices, nil
}

func readUSBAttribute(devicePath, attribute string) (string, error) {
	path := filepath.Join(devicePath, attribute)

	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(content)), nil
}

// matchUSBDevice compara o número de série da URI CUPS
// com os números de série encontrados no inventário USB.
func matchUSBDevice(uri string, devices []usbDevice) string {
	parsedURI, err := url.Parse(uri)
	if err != nil || parsedURI.Scheme != "usb" {
		return "unknown"
	}

	serial := strings.TrimSpace(parsedURI.Query().Get("serial"))
	if serial == "" {
		return "unknown"
	}

	matches := 0

	for _, device := range devices {
		if device.Serial == serial {
			matches++
		}
	}

	switch matches {
	case 0:
		return "absent"
	case 1:
		return "present"
	default:
		// Números de série duplicados não permitem
		// identificar o dispositivo com segurança.
		return "unknown"
	}
}

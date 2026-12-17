package discovery

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

type windowsPrinterRecord struct {
	Name          string `json:"Name"`
	PortName      string `json:"PortName"`
	PrinterStatus int    `json:"PrinterStatus"`
	WorkOffline   bool   `json:"WorkOffline"`
	Default       bool   `json:"Default"`
	Network       bool   `json:"Network"`
	Local         bool   `json:"Local"`
}

func parseWindowsPrinters(data []byte) ([]Printer, error) {
	if len(strings.TrimSpace(string(data))) == 0 {
		return []Printer{}, nil
	}

	var records []windowsPrinterRecord
	trimmed := bytes.TrimSpace(data)

	switch trimmed[0] {
	case '{':
		var record windowsPrinterRecord
		if err := json.Unmarshal(trimmed, &record); err != nil {
			return nil, fmt.Errorf("resposta inválida do Windows Spooler: %w", err)
		}
		records = append(records, record)

	case '[':
		if err := json.Unmarshal(trimmed, &records); err != nil {
			return nil, fmt.Errorf("resposta inválida do Windows Spooler: %w", err)
		}

	default:
		return nil, fmt.Errorf("resposta inválida do Windows Spooler: formato JSON inesperado")
	}

	printers := make([]Printer, 0, len(records))

	for _, record := range records {
		name := strings.TrimSpace(record.Name)
		port := strings.TrimSpace(record.PortName)

		if name == "" {
			continue
		}

		connection := windowsConnectionType(record)

		uri := "windows://spooler/" + url.PathEscape(name)
		if port != "" {
			uri += "?port=" + url.QueryEscape(port)
		}

		status := windowsQueueStatus(record.PrinterStatus)
		enabled := !record.WorkOffline &&
			record.PrinterStatus != 6 &&
			record.PrinterStatus != 7

		printers = append(printers, Printer{
			Name:               name,
			URI:                uri,
			ConnectionType:     connection,
			Source:             "windows-spooler",
			QueueStatus:        status,
			Enabled:            enabled,
			Accepting:          enabled,
			DeviceReachability: "unknown",
			PhysicalDeviceID:   physicalDeviceID(uri, name),
			IsDefault:          record.Default,
		})
	}

	return printers, nil
}

func windowsConnectionType(record windowsPrinterRecord) string {
	port := strings.ToUpper(strings.TrimSpace(record.PortName))

	switch {
	case strings.HasPrefix(port, "USB"):
		return "usb"

	case record.Network,
		strings.HasPrefix(port, "IP_"),
		strings.HasPrefix(port, "WSD"),
		strings.HasPrefix(port, "\\\\"),
		strings.Contains(port, "TCP"):
		return "network"

	case port == "":
		return "unknown"

	default:
		return "other"
	}
}

func windowsQueueStatus(status int) string {
	switch status {
	case 3:
		return "idle"
	case 4:
		return "printing"
	case 5:
		return "warmup"
	case 6:
		return "stopped"
	case 7:
		return "offline"
	case 0:
		return "unknown"
	default:
		return "other"
	}
}

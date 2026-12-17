package api

import "faturaja-agent/internal/discovery"

func MapPrinters(discovered []discovery.Printer) []Printer {
	result := make([]Printer, 0, len(discovered))

	for _, p := range discovered {
		result = append(result, Printer{
			Name:               p.Name,
			Queue:              p.Name,
			Type:               p.ConnectionType,
			URI:                p.URI,
			Status:             p.DeviceReachability,
			IsDefault:          p.IsDefault,
			Source:             p.Source,
			QueueStatus:        p.QueueStatus,
			Enabled:            p.Enabled,
			Accepting:          p.Accepting,
			StatusMessage:      p.StatusMessage,
			DeviceReachability: p.DeviceReachability,
			PhysicalDeviceID:   p.PhysicalDeviceID,
		})
	}

	return result
}

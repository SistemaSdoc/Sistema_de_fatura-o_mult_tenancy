package discovery

import (
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"strings"
)

type Printer struct {
	Name               string `json:"name"`
	URI                string `json:"uri"`
	ConnectionType     string `json:"connection_type"`
	Source             string `json:"source"`
	QueueStatus        string `json:"queue_status"`
	Enabled            bool   `json:"enabled"`
	Accepting          bool   `json:"accepting"`
	StatusMessage      string `json:"status_message,omitempty"`
	DeviceReachability string `json:"device_reachability"`
	PhysicalDeviceID   string `json:"physical_device_id"`
	IsDefault          bool   `json:"is_default"`
}

func connectionType(uri string) string {
	uri = strings.ToLower(strings.TrimSpace(uri))

	switch {
	case strings.HasPrefix(uri, "usb://"):
		return "usb"

	case strings.HasPrefix(uri, "socket://"),
		strings.HasPrefix(uri, "ipp://"),
		strings.HasPrefix(uri, "ipps://"),
		strings.HasPrefix(uri, "lpd://"),
		strings.HasPrefix(uri, "http://"),
		strings.HasPrefix(uri, "https://"):
		return "network"

	case uri == "":
		return "unknown"

	default:
		return "other"
	}
}

// normalizeDeviceURI normaliza a URI sem remover informação
// que possa distinguir dispositivos físicos diferentes.
func normalizeDeviceURI(rawURI string) string {
	rawURI = strings.TrimSpace(rawURI)

	if rawURI == "" {
		return ""
	}

	parsed, err := url.Parse(rawURI)
	if err != nil {
		return rawURI
	}

	parsed.Scheme = strings.ToLower(parsed.Scheme)
	parsed.Host = strings.ToLower(parsed.Host)
	parsed.Fragment = ""

	// Ordena os parâmetros para que URIs equivalentes
	// tenham a mesma representação.
	parsed.RawQuery = parsed.Query().Encode()

	return parsed.String()
}

// physicalDeviceID gera um identificador estável para o dispositivo.
// Filas com a mesma URI normalizada partilham o mesmo identificador.
func physicalDeviceID(uri, queueName string) string {
	normalized := normalizeDeviceURI(uri)

	if normalized == "" {
		// Sem URI não podemos afirmar que duas filas
		// representam o mesmo dispositivo.
		normalized = "queue:" + queueName
	} else {
		normalized = "device:" + normalized
	}

	hash := sha256.Sum256([]byte(normalized))

	return "dev_" + hex.EncodeToString(hash[:16])
}

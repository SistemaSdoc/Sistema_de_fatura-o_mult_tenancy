package discovery

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"time"
)

const networkDialTimeout = 2 * time.Second

// networkEndpoint extrai o endereço TCP de uma URI de impressora
// já configurada no CUPS. Não procura dispositivos na rede.
func networkEndpoint(rawURI string) (string, error) {
	parsed, err := url.Parse(rawURI)
	if err != nil {
		return "", fmt.Errorf("URI inválida: %w", err)
	}

	host := parsed.Hostname()
	if host == "" {
		return "", fmt.Errorf("URI sem endereço de destino")
	}

	port := parsed.Port()
	if port == "" {
		switch parsed.Scheme {
		case "socket":
			port = "9100"
		case "ipp", "ipps":
			port = "631"
		case "lpd":
			port = "515"
		case "http":
			port = "80"
		case "https":
			port = "443"
		default:
			return "", fmt.Errorf("protocolo de rede não suportado: %s", parsed.Scheme)
		}
	}

	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return "", fmt.Errorf("porta inválida: %s", port)
	}

	return net.JoinHostPort(host, port), nil
}

// checkNetworkReachability verifica apenas se o endpoint TCP configurado
// aceita uma ligação. Não envia trabalhos nem dados de impressão.
func checkNetworkReachability(rawURI string) string {
	endpoint, err := networkEndpoint(rawURI)
	if err != nil {
		return "unknown"
	}

	conn, err := net.DialTimeout("tcp", endpoint, networkDialTimeout)
	if err != nil {
		return "unreachable"
	}

	_ = conn.Close()
	return "reachable"
}

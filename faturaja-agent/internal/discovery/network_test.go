package discovery

import (
	"net"
	"strconv"
	"testing"
)

func TestNetworkEndpointDefaults(t *testing.T) {
	tests := []struct {
		uri      string
		expected string
	}{
		{"socket://192.168.1.50", "192.168.1.50:9100"},
		{"ipp://192.168.1.50", "192.168.1.50:631"},
		{"ipps://printer.local", "printer.local:631"},
		{"lpd://192.168.1.50", "192.168.1.50:515"},
		{"http://192.168.1.50", "192.168.1.50:80"},
		{"https://192.168.1.50", "192.168.1.50:443"},
		{"socket://192.168.1.50:9200", "192.168.1.50:9200"},
	}

	for _, test := range tests {
		t.Run(test.uri, func(t *testing.T) {
			got, err := networkEndpoint(test.uri)
			if err != nil {
				t.Fatalf("erro inesperado: %v", err)
			}

			if got != test.expected {
				t.Errorf("esperado %s, obtido %s", test.expected, got)
			}
		})
	}
}

func TestNetworkEndpointRejectsInvalidURI(t *testing.T) {
	tests := []string{
		"socket://",
		"socket://printer.local:99999",
		"usb://EPSON/TM-T88IV",
		"unknown://printer.local",
	}

	for _, uri := range tests {
		if _, err := networkEndpoint(uri); err == nil {
			t.Errorf("esperava erro para URI %q", uri)
		}
	}
}

func TestCheckNetworkReachability(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("não foi possível abrir porta de teste: %v", err)
	}
	defer listener.Close()

	port := listener.Addr().(*net.TCPAddr).Port
	uri := "socket://127.0.0.1:" + strconv.Itoa(port)

	if got := checkNetworkReachability(uri); got != "reachable" {
		t.Errorf("esperado reachable, obtido %s", got)
	}
}

func TestCheckNetworkReachabilityUnknown(t *testing.T) {
	if got := checkNetworkReachability("uri-invalida"); got != "unknown" {
		t.Errorf("esperado unknown, obtido %s", got)
	}
}

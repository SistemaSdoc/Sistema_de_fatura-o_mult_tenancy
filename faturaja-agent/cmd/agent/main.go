package main

import (
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"faturaja-agent/internal/api"
	"faturaja-agent/internal/discovery"
)

const (
	agentVersion = "0.1.0"
	heartbeatInterval = 30 * time.Second
	syncInterval = 5 * time.Minute
)

func credentialPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(dir, "faturaja-agent", "credential"), nil
}

func loadCredential() (string, error) {
	path, err := credentialPath()
	if err != nil {
		return "", err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(data)), nil
}

func saveCredential(token string) error {
	path, err := credentialPath()
	if err != nil {
		return err
	}

	dir := filepath.Dir(path)

	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	if err := os.WriteFile(path, []byte(token), 0600); err != nil {
		return err
	}

	return nil
}

func pair(client *api.Client, hostname string) (string, error) {
	code := strings.TrimSpace(os.Getenv("FJ_PAIR_CODE"))
	if code == "" {
		return "", fmt.Errorf("FJ_PAIR_CODE não foi definido")
	}

	result, err := client.Pair(api.PairRequest{
		Code:         code,
		Name:         hostname,
		Hostname:     hostname,
		Platform:     runtime.GOOS,
		Architecture: runtime.GOARCH,
		AgentVersion: agentVersion,
		Capabilities: []string{"cups", "usb", "network", "escpos"},
	})
	if err != nil {
		return "", err
	}

	if result.Credential == "" {
		return "", fmt.Errorf("Laravel não devolveu uma credencial")
	}

	if err := saveCredential(result.Credential); err != nil {
		return "", fmt.Errorf("pairing concluído, mas não foi possível guardar credencial: %w", err)
	}

	return result.Credential, nil
}

func syncPrinters(client *api.Client) error {
	printers, err := discovery.Discover()
	if err != nil {
		return err
	}

	result, err := client.SyncPrinters(api.MapPrinters(printers))
	if err != nil {
		return err
	}

	fmt.Printf(
		"Inventário sincronizado: %d impressoras descobertas; %s\n",
		result.DiscoveredCount,
		result.SyncedAt,
	)

	return nil
}

func heartbeat(client *api.Client) error {
	result, err := client.Heartbeat(agentVersion)
	if err != nil {
		return err
	}

	fmt.Printf("Heartbeat: %s | Agente: %s\n", result.Status, result.AgentID)

	return nil
}

func main() {

	baseURL := strings.TrimSpace(os.Getenv("FJ_API_URL"))
	if baseURL == "" {
		fmt.Fprintln(os.Stderr, "Define FJ_API_URL com o endereço-base do Laravel.")
		os.Exit(1)
	}

	hostname, err := os.Hostname()
	if err != nil {
		hostname = "faturaja-agent"
	}

	token, err := loadCredential()

	if err != nil && !os.IsNotExist(err) {
		fmt.Fprintln(os.Stderr, "Erro ao ler credencial:", err)
		os.Exit(1)
	}

	client := api.NewClient(baseURL, "")

	if token == "" {
		token, err = pair(client, hostname)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Erro no pairing:", err)
			os.Exit(1)
		}

		fmt.Println("Agente emparelhado com sucesso.")
	}

	client.Token = token

	if err := heartbeat(client); err != nil {
		fmt.Fprintln(os.Stderr, "Erro no heartbeat inicial:", err)
		os.Exit(1)
	}

	if err := syncPrinters(client); err != nil {
		fmt.Fprintln(os.Stderr, "Erro na sincronização inicial:", err)
		os.Exit(1)
	}

	heartbeatTicker := time.NewTicker(heartbeatInterval)
	syncTicker := time.NewTicker(syncInterval)
	defer heartbeatTicker.Stop()
	defer syncTicker.Stop()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)

	fmt.Println("FaturaJá Agent activo.")

	for {
		select {
		case <-heartbeatTicker.C:
			if err := heartbeat(client); err != nil {
				fmt.Fprintln(os.Stderr, "Falha no heartbeat:", err)
			}

		case <-syncTicker.C:
			if err := syncPrinters(client); err != nil {
				fmt.Fprintln(os.Stderr, "Falha na sincronização:", err)
			}

		case <-signals:
			fmt.Println("A encerrar FaturaJá Agent.")
			return
		}
	}
}
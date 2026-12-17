package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"faturaja-agent/internal/api"
	"faturaja-agent/internal/discovery"
	"faturaja-agent/internal/worker"
)

const (
	agentVersion      = "0.2.0"
	heartbeatInterval = 30 * time.Second
	syncInterval      = 5 * time.Minute
	jobInterval       = 2 * time.Second
	maxRetryDelay     = 30 * time.Second
)

func isRetryable(err error) bool {
	return api.IsRetryable(err) || discovery.IsRetryable(err)
}

func retryDelay(failures int) time.Duration {
	delay := 2 * time.Second

	for i := 1; i < failures && delay < maxRetryDelay; i++ {
		delay *= 2
	}

	if delay > maxRetryDelay {
		return maxRetryDelay
	}

	return delay
}

func waitContext(ctx context.Context, delay time.Duration) bool {
	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

type authGate struct {
	mu      sync.RWMutex
	blocked bool
}

func (g *authGate) Block() {
	g.mu.Lock()
	g.blocked = true
	g.mu.Unlock()
}

func (g *authGate) Unblock() {
	g.mu.Lock()
	g.blocked = false
	g.mu.Unlock()
}

func (g *authGate) Blocked() bool {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.blocked
}

type printerStore struct {
	mu       sync.RWMutex
	printers []api.ConfiguredPrinter
}

func (s *printerStore) Get() []api.ConfiguredPrinter {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]api.ConfiguredPrinter, len(s.printers))
	copy(result, s.printers)

	return result
}

func (s *printerStore) Set(printers []api.ConfiguredPrinter) {
	result := make([]api.ConfiguredPrinter, len(printers))
	copy(result, printers)

	s.mu.Lock()
	s.printers = result
	s.mu.Unlock()
}

func printerConfigPath() (string, error) {
	path, err := credentialPath()
	if err != nil {
		return "", err
	}

	return filepath.Join(filepath.Dir(path), "printers.json"), nil
}

func savePrinters(printers []api.ConfiguredPrinter) error {
	path, err := printerConfigPath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(printers, "", "  ")
	if err != nil {
		return fmt.Errorf("serialização do inventário: %w", err)
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("criação da pasta de configuração: %w", err)
	}

	tmp, err := os.CreateTemp(dir, ".printers-*.tmp")
	if err != nil {
		return err
	}

	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	if err := tmp.Chmod(0600); err != nil {
		tmp.Close()
		return err
	}

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}

	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}

	if err := tmp.Close(); err != nil {
		return err
	}

	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}

	return nil
}

func loadPrinters() ([]api.ConfiguredPrinter, error) {
	path, err := printerConfigPath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var printers []api.ConfiguredPrinter
	if err := json.Unmarshal(data, &printers); err != nil {
		return nil, fmt.Errorf("inventário local inválido: %w", err)
	}

	return printers, nil
}

type syncManager struct {
	client *api.Client
	store  *printerStore
	mu     sync.Mutex
}

func credentialPath() (string, error) {
	dir, err := agentConfigDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(dir, "credential"), nil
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

	token := strings.TrimSpace(string(data))
	if token == "" {
		return "", fmt.Errorf("credencial local vazia")
	}

	return token, nil
}

func saveCredential(token string) error {
	token = strings.TrimSpace(token)
	if token == "" {
		return fmt.Errorf("não é permitido guardar uma credencial vazia")
	}

	path, err := credentialPath()
	if err != nil {
		return err
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("criação da pasta de credenciais: %w", err)
	}

	tmp, err := os.CreateTemp(dir, ".credential-*.tmp")
	if err != nil {
		return fmt.Errorf("criação do ficheiro temporário: %w", err)
	}

	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	if err := tmp.Chmod(0600); err != nil {
		_ = tmp.Close()
		return err
	}

	if _, err := tmp.WriteString(token); err != nil {
		_ = tmp.Close()
		return err
	}

	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}

	if err := tmp.Close(); err != nil {
		return err
	}

	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("substituição atómica da credencial: %w", err)
	}

	dirHandle, err := os.Open(dir)
	if err == nil {
		_ = dirHandle.Sync()
		_ = dirHandle.Close()
	}

	return nil
}

func capabilitiesForPlatform(platform string) []string {
	switch platform {
	case "linux":
		return []string{"cups", "usb", "network", "escpos"}
	case "darwin":
		return []string{"cups", "network", "escpos"}
	case "windows":
		return []string{"windows_spooler", "network", "escpos"}
	default:
		return []string{"network", "escpos"}
	}
}

func pair(client *api.Client, hostname, code string) (string, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return "", fmt.Errorf("código de emparelhamento vazio")
	}

	result, err := client.Pair(api.PairRequest{
		Code:         code,
		Name:         hostname,
		Hostname:     hostname,
		Platform:     runtime.GOOS,
		Architecture: runtime.GOARCH,
		AgentVersion: agentVersion,
		Capabilities: capabilitiesForPlatform(runtime.GOOS),
	})
	if err != nil {
		return "", err
	}

	if result.Credential == "" {
		return "", fmt.Errorf("Laravel não devolveu uma credencial")
	}

	if err := saveCredential(result.Credential); err != nil {
		return "", fmt.Errorf(
			"pairing concluído, mas não foi possível guardar credencial: %w",
			err,
		)
	}

	return result.Credential, nil
}

func pairWithRetry(
	ctx context.Context,
	client *api.Client,
	hostname string,
	code string,
) (string, error) {
	failures := 0

	for {
		token, err := pair(client, hostname, code)
		if err == nil {
			return token, nil
		}

		if !api.IsRetryable(err) {
			return "", err
		}

		failures++
		delay := retryDelay(failures)

		fmt.Fprintf(
			os.Stderr,
			"Pairing temporariamente indisponível: %v. Nova tentativa em %s.\\n",
			err,
			delay,
		)

		if !waitContext(ctx, delay) {
			return "", ctx.Err()
		}
	}
}

func syncPrinters(
	client *api.Client,
) ([]api.ConfiguredPrinter, error) {
	printers, err := discovery.Discover()
	if err != nil {
		return nil, err
	}

	result, err := client.SyncPrinters(api.MapPrinters(printers))
	if err != nil {
		return nil, err
	}

	fmt.Printf(
		"Inventário sincronizado: %d impressoras descobertas; %s\n",
		result.DiscoveredCount,
		result.SyncedAt,
	)

	fmt.Printf(
		"Impressoras configuradas no servidor: %d\n",
		len(result.Configured),
	)

	for _, printer := range result.Configured {
		fmt.Printf(
			"  - %s | Fila: %s | Tipo: %s | Padrão: %t | ID: %s\n",
			printer.Name,
			printer.Queue,
			printer.Type,
			printer.IsDefault,
			printer.ID,
		)
	}

	return result.Configured, nil
}

func heartbeat(client *api.Client) error {
	result, err := client.Heartbeat(agentVersion)
	if err != nil {
		return err
	}

	fmt.Printf(
		"Heartbeat: %s | Agente: %s\n",
		result.Status,
		result.AgentID,
	)

	return nil
}

func (m *syncManager) Refresh() ([]api.ConfiguredPrinter, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	printers, err := syncPrinters(m.client)
	if err != nil {
		return nil, err
	}

	if err := savePrinters(printers); err != nil {
		return nil, fmt.Errorf(
			"não foi possível persistir o inventário; configuração anterior preservada: %w",
			err,
		)
	}

	m.store.Set(printers)

	return printers, nil
}

func validateHeartbeat(
	gate *authGate,
	check func() error,
) error {
	err := check()

	if api.IsAuthError(err) {
		gate.Block()
		return err
	}

	if err == nil {
		gate.Unblock()
	}

	return err
}

func heartbeatLoop(
	ctx context.Context,
	client *api.Client,
	gate *authGate,
	wg *sync.WaitGroup,
) {
	defer wg.Done()

	failures := 0
	delay := time.Duration(0)

	for {
		if delay > 0 && !waitContext(ctx, delay) {
			return
		}

		err := validateHeartbeat(gate, func() error {
			return heartbeat(client)
		})

		if err != nil {
			fmt.Fprintln(os.Stderr, "Falha no heartbeat:", err)

			if api.IsAuthError(err) {
				fmt.Fprintln(
					os.Stderr,
					"Autenticação rejeitada. Sincronização e novos trabalhos suspensos.",
				)
			}

			if api.IsRetryable(err) {
				failures++
				delay = retryDelay(failures)
			} else {
				failures = 0
				delay = heartbeatInterval
			}
		} else {
			fmt.Println("Heartbeat validado. Autenticação confirmada.")
			failures = 0
			delay = heartbeatInterval
		}
	}
}

func syncLoop(
	ctx context.Context,
	manager *syncManager,
	gate *authGate,
	wg *sync.WaitGroup,
) {
	defer wg.Done()

	failures := 0
	delay := time.Duration(0)

	for {
		if delay > 0 && !waitContext(ctx, delay) {
			return
		}

		if gate.Blocked() {
			delay = heartbeatInterval
			continue
		}

		_, err := manager.Refresh()
		if err != nil {
			if api.IsAuthError(err) {
				gate.Block()
			}

			fmt.Fprintln(os.Stderr, "Falha na sincronização:", err)

			if isRetryable(err) {
				failures++
				delay = retryDelay(failures)
			} else {
				failures = 0
				delay = syncInterval
			}
		} else {
			failures = 0
			delay = syncInterval
		}
	}
}

func workerLoop(
	ctx context.Context,
	client *api.Client,
	store *printerStore,
	manager *syncManager,
	gate *authGate,
	wg *sync.WaitGroup,
) {
	defer wg.Done()

	failures := 0

	for {
		if ctx.Err() != nil {
			return
		}

		if gate.Blocked() {
			if !waitContext(ctx, heartbeatInterval) {
				return
			}
			continue
		}

		_, err := worker.ProcessOneContext(
			ctx,
			client,
			store.Get(),
			func(refreshCtx context.Context) ([]api.ConfiguredPrinter, error) {
				if err := refreshCtx.Err(); err != nil {
					return nil, err
				}

				printers, err := manager.Refresh()
				if err != nil {
					return nil, err
				}

				if err := refreshCtx.Err(); err != nil {
					return nil, err
				}

				return printers, nil
			},
		)

		if ctx.Err() != nil {
			return
		}

		delay := jobInterval

		if err != nil {
			fmt.Fprintln(
				os.Stderr,
				"Falha no processamento do trabalho:",
				err,
			)

			if api.IsAuthError(err) {
				gate.Block()
				fmt.Fprintln(
					os.Stderr,
					"Autenticação rejeitada. Novos claims suspensos.",
				)
			}

			if isRetryable(err) {
				failures++
				delay = retryDelay(failures)
			} else {
				failures = 0
			}
		} else {
			failures = 0
		}

		if !waitContext(ctx, delay) {
			return
		}
	}
}

func runAgent(ctx context.Context) error {
	baseURL, err := resolveAPIBaseURL()
	if err != nil {
		return err
	}

	token, err := loadCredential()
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf(
				"sem credencial local; execute primeiro o comando administrativo 'pair'",
			)
		}

		return fmt.Errorf("erro ao ler credencial: %w", err)
	}

	client := api.NewClient(baseURL, token)

	store := &printerStore{}

	cachedPrinters, cacheErr := loadPrinters()
	if cacheErr != nil && !os.IsNotExist(cacheErr) {
		fmt.Fprintln(
			os.Stderr,
			"Aviso: inventário local não pôde ser carregado:",
			cacheErr,
		)
	} else if cacheErr == nil {
		store.Set(cachedPrinters)
		fmt.Printf(
			"Inventário local recuperado: %d impressoras configuradas.\n",
			len(cachedPrinters),
		)
	}

	manager := &syncManager{
		client: client,
		store:  store,
	}

	gate := &authGate{blocked: true}

	fmt.Println(
		"FaturaJá Agent iniciado. A recuperar ligação e serviços.",
	)

	diagnosticOnly := strings.TrimSpace(
		os.Getenv("FJ_DIAGNOSTIC_ONLY"),
	) == "1"

	if diagnosticOnly {
		fmt.Println(
			"Modo diagnóstico activo: heartbeat e sincronização sem reclamar trabalhos nem imprimir.",
		)
	}

	var wg sync.WaitGroup

	workers := 2
	if !diagnosticOnly {
		workers++
	}

	wg.Add(workers)

	go heartbeatLoop(ctx, client, gate, &wg)
	go syncLoop(ctx, manager, gate, &wg)

	if !diagnosticOnly {
		go workerLoop(ctx, client, store, manager, gate, &wg)
	}

	<-ctx.Done()

	fmt.Println(
		"A encerrar FaturaJá Agent. A aguardar conclusão do trabalho em curso...",
	)

	wg.Wait()

	fmt.Println("FaturaJá Agent encerrado.")
	return nil
}

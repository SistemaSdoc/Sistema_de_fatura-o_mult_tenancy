package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"

	"faturaja-agent/internal/api"
	"golang.org/x/term"
)

func runAdministrativeCommand(args []string) (bool, error) {
	if len(args) == 0 {
		return false, nil
	}
	if args[0] != "pair" {
		return true, fmt.Errorf("comando desconhecido %q; comando disponível: pair", args[0])
	}
	return true, runPairCommand(args[1:])
}

func runPairCommand(args []string) error {
	apiURL := ""

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--api-url":
			if i+1 >= len(args) {
				return fmt.Errorf("falta o endereço depois de --api-url")
			}
			i++
			apiURL = args[i]
		default:
			return fmt.Errorf("argumento desconhecido: %s", args[i])
		}
	}

	if apiURL == "" {
		apiURL = strings.TrimSpace(os.Getenv("FJ_API_URL"))
	}

	if apiURL == "" {
		config, err := loadAgentConfig()
		if err == nil {
			apiURL = config.APIBaseURL
		} else if !os.IsNotExist(err) {
			return fmt.Errorf("não foi possível carregar a configuração: %w", err)
		}
	}

	if apiURL == "" {
		reader := bufio.NewReader(os.Stdin)
		fmt.Print("Endereço da API [https://app.factura-ja.ao]: ")

		value, err := reader.ReadString('\n')
		if err != nil && len(value) == 0 {
			return fmt.Errorf("não foi possível ler o endereço da API: %w", err)
		}

		apiURL = strings.TrimSpace(value)
		if apiURL == "" {
			apiURL = "https://app.factura-ja.ao"
		}
	}

	validatedURL, err := validateAPIBaseURL(apiURL)
	if err != nil {
		return err
	}

	if err := saveAgentConfig(agentConfig{APIBaseURL: validatedURL}); err != nil {
		return fmt.Errorf("não foi possível guardar a configuração da API: %w", err)
	}

	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return fmt.Errorf("o código deve ser introduzido num terminal interactivo")
	}

	fmt.Print("Código de emparelhamento: ")
	codeBytes, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()

	if err != nil {
		return fmt.Errorf("não foi possível ler o código de forma segura: %w", err)
	}

	code := strings.TrimSpace(string(codeBytes))
	for i := range codeBytes {
		codeBytes[i] = 0
	}

	if code == "" {
		return fmt.Errorf("código de emparelhamento vazio")
	}

	hostname, err := os.Hostname()
	if err != nil {
		return fmt.Errorf("não foi possível identificar o computador: %w", err)
	}
	if strings.TrimSpace(hostname) == "" {
		return fmt.Errorf("nome do computador vazio")
	}

	client := api.NewClient(validatedURL, "")
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if _, err := pairWithRetry(ctx, client, hostname, code); err != nil {
		return fmt.Errorf("emparelhamento falhou: %w", err)
	}

	fmt.Println("Emparelhamento concluído. Credencial guardada com sucesso.")
	return nil
}

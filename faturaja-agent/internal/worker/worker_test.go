package worker

import (
	"context"
	"encoding/base64"
	"errors"
	"faturaja-agent/internal/api"
	"faturaja-agent/internal/printing"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestProcessOneContextStopsBeforeClaimWhenCancelled(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("não deveria enviar pedido HTTP com contexto cancelado")
	}))
	defer server.Close()

	client := api.NewClient(server.URL, "")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	processed, err := ProcessOneContext(ctx, client, nil, nil)

	if processed {
		t.Fatal("não deveria processar trabalho")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("erro = %v; esperado context.Canceled", err)
	}
}

func TestProcessOneContextPropagatesAuthenticationError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"message":"Unauthenticated."}`))
	}))
	defer server.Close()

	client := api.NewClient(server.URL, "")
	processed, err := ProcessOneContext(
		context.Background(),
		client,
		nil,
		nil,
	)

	if processed {
		t.Fatal("não deveria processar trabalho")
	}
	if !api.IsAuthError(err) {
		t.Fatalf("esperava erro de autenticação 401; obtive %v", err)
	}
}

func TestProcessOneContextRecoversAfterTemporaryAPIError(t *testing.T) {
	var requests atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/print-agent/jobs/claim" {
			t.Errorf("endpoint inesperado: %s", r.URL.Path)
			http.Error(w, "endpoint inesperado", http.StatusNotFound)
			return
		}

		attempt := requests.Add(1)

		if attempt == 1 {
			http.Error(w, `{"message":"Service temporarily unavailable"}`,
				http.StatusServiceUnavailable)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"success":true,"job":null}`))
	}))
	defer server.Close()

	client := api.NewClient(server.URL, "")
	ctx := context.Background()

	// Primeira tentativa: falha temporária.
	processed, err := ProcessOneContext(ctx, client, nil, nil)

	if processed {
		t.Fatal("não deveria processar trabalho na primeira tentativa")
	}
	if err == nil {
		t.Fatal("esperava erro temporário da API")
	}
	if !api.IsRetryable(err) {
		t.Fatalf("erro deveria ser recuperável: %v", err)
	}

	// Segunda tentativa: API recuperada.
	processed, err = ProcessOneContext(ctx, client, nil, nil)

	if err != nil {
		t.Fatalf("worker não recuperou a comunicação: %v", err)
	}
	if processed {
		t.Fatal("não deveria indicar impressão quando não existe trabalho")
	}

	if got := requests.Load(); got != 2 {
		t.Fatalf("foram feitas %d chamadas; esperadas 2", got)
	}
}

func TestProcessOneContextRecoversAfterConnectionRefused(t *testing.T) {
	var requests atomic.Int32

	// Reservar uma porta local e libertá-la para simular ligação recusada.
	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("não foi possível reservar porta: %v", err)
	}

	address := probe.Addr().String()

	if err := probe.Close(); err != nil {
		t.Fatalf("não foi possível libertar porta: %v", err)
	}

	client := api.NewClient("http://"+address, "")

	// Primeira tentativa: servidor inexistente.
	processed, err := ProcessOneContext(
		context.Background(), client, nil, nil,
	)

	if processed {
		t.Fatal("não deveria processar trabalho")
	}
	if err == nil {
		t.Fatal("esperava falha de ligação")
	}
	if !api.IsRetryable(err) {
		t.Fatalf("falha de ligação deveria ser recuperável: %v", err)
	}

	// Recuperar o mesmo endereço: iniciar servidor na porta libertada.
	listener, err := net.Listen("tcp", address)
	if err != nil {
		t.Fatalf("não foi possível iniciar servidor de recuperação: %v", err)
	}

	server := httptest.NewUnstartedServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			requests.Add(1)

			if r.URL.Path != "/api/print-agent/jobs/claim" {
				http.Error(w, "endpoint inesperado", http.StatusNotFound)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"success":true,"job":null}`))
		},
	))

	server.Listener = listener
	server.Start()
	defer server.Close()

	// Atualizar a URL para o servidor recuperado.
	client.BaseURL = server.URL

	processed, err = ProcessOneContext(
		context.Background(), client, nil, nil,
	)

	if err != nil {
		t.Fatalf("worker não recuperou após restabelecimento: %v", err)
	}
	if processed {
		t.Fatal("não deveria indicar trabalho processado")
	}
	if got := requests.Load(); got != 1 {
		t.Fatalf("foram recebidas %d chamadas; esperada 1", got)
	}
}

type fakePrinter struct {
	submitCalls int
	waitCalls   int
}

func (p *fakePrinter) SubmitRaw(
	ctx context.Context,
	queue string,
	payload []byte,
) (printing.PrintResult, error) {
	p.submitCalls++

	if queue != "TEST_QUEUE" {
		return printing.PrintResult{}, fmt.Errorf("fila inesperada: %s", queue)
	}

	if string(payload) != "TEST_PRINT" {
		return printing.PrintResult{}, fmt.Errorf("payload inesperado")
	}

	return printing.PrintResult{
		Started:   true,
		RequestID: "TEST-123",
	}, nil
}

func (p *fakePrinter) WaitForCompletion(
	ctx context.Context,
	queue, requestID string,
) error {
	p.waitCalls++

	if requestID != "TEST-123" {
		return fmt.Errorf("request ID inesperado: %s", requestID)
	}

	return nil
}

func TestProcessOneDoesNotReprintWhenCompleteConfirmationFails(t *testing.T) {
	var claims atomic.Int32
	var starts atomic.Int32
	var completes atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		switch r.URL.Path {
		case "/api/print-agent/jobs/claim":
			claims.Add(1)
			_, _ = w.Write([]byte(`{
				"success": true,
				"job": {
					"id": "job-123",
					"printer_id": "printer-123",
					"document_type": "FR",
					"document_id": "FR A/2026/0001",
					"lease_token": "lease-123",
					"payload_base64": "` + base64.StdEncoding.EncodeToString([]byte("TEST_PRINT")) + `"
				}
			}`))

		case "/api/print-agent/jobs/job-123/start":
			starts.Add(1)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"success":true}`))

		case "/api/print-agent/jobs/job-123/complete":
			completes.Add(1)
			http.Error(w, `{"message":"temporary failure"}`, http.StatusServiceUnavailable)

		default:
			t.Errorf("endpoint inesperado: %s", r.URL.Path)
			http.Error(w, "not found", http.StatusNotFound)
		}
	}))
	defer server.Close()

	client := api.NewClient(server.URL, "")
	printer := &fakePrinter{}

	configuredPrinters := []api.ConfiguredPrinter{
		{
			ID:    "printer-123",
			Type:  "cups",
			Queue: "TEST_QUEUE",
		},
	}

	processed, err := ProcessOneContextWithPrinter(
		context.Background(),
		client,
		configuredPrinters,
		nil,
		printer,
	)

	if !processed {
		t.Fatal("o trabalho deveria ter sido recebido")
	}

	if err == nil {
		t.Fatal("esperava erro porque Laravel não confirmou complete")
	}

	if !api.IsRetryable(err) {
		t.Fatalf("esperava erro recuperável: %v", err)
	}

	if printer.submitCalls != 1 {
		t.Fatalf("impressão executada %d vezes; esperada 1", printer.submitCalls)
	}

	if printer.waitCalls != 1 {
		t.Fatalf("esperas CUPS: %d; esperada 1", printer.waitCalls)
	}

	if got := claims.Load(); got != 1 {
		t.Fatalf("claims: %d; esperado 1", got)
	}

	if got := starts.Load(); got != 1 {
		t.Fatalf("inícios: %d; esperado 1", got)
	}

	if got := completes.Load(); got != 1 {
		t.Fatalf("confirmações: %d; esperada 1", got)
	}

	if !strings.Contains(
		err.Error(),
		"não reimprimir automaticamente",
	) {
		t.Fatalf("mensagem de erro inesperada: %v", err)
	}
	if printer.waitCalls != 1 {
		t.Fatalf("esperas CUPS %d; esperada 1", printer.waitCalls)
	}

	if claims.Load() != 1 || starts.Load() != 1 || completes.Load() != 1 {
		t.Fatalf(
			"chamadas inesperadas: claim=%d start=%d complete=%d",
			claims.Load(), starts.Load(), completes.Load(),
		)
	}
}

package api

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestIsRetryableHTTPStatus(t *testing.T) {
	tests := []struct {
		status    int
		retryable bool
	}{
		{http.StatusOK, false},
		{http.StatusBadRequest, false},
		{http.StatusUnauthorized, false},
		{http.StatusForbidden, false},
		{http.StatusNotFound, false},
		{http.StatusRequestTimeout, true},
		{http.StatusTooManyRequests, true},
		{http.StatusInternalServerError, true},
		{http.StatusBadGateway, true},
		{http.StatusServiceUnavailable, true},
	}

	for _, tt := range tests {
		t.Run(http.StatusText(tt.status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(tt.status)
					_, _ = w.Write([]byte("test"))
				},
			))
			defer server.Close()

			client := NewClient(server.URL, "")
			err := client.doJSON(http.MethodGet, "/", nil, nil)

			if tt.status == http.StatusOK {
				if err != nil {
					t.Fatalf("não esperava erro: %v", err)
				}
				return
			}

			if err == nil {
				t.Fatal("esperava erro HTTP")
			}

			if got := IsRetryable(err); got != tt.retryable {
				t.Fatalf("IsRetryable() = %t; esperado %t", got, tt.retryable)
			}
		})
	}
}

func TestIsRetryableNetworkError(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	server.Close()

	client := NewClient(server.URL, "")
	err := client.doJSON(http.MethodGet, "/", nil, nil)

	if err == nil {
		t.Fatal("esperava erro de comunicação")
	}

	if !IsRetryable(err) {
		t.Fatalf("erro de rede deveria ser recuperável: %v", err)
	}
}

func TestDoJSONContextCancellation(t *testing.T) {
	started := make(chan struct{})

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			close(started)
			<-r.Context().Done()
		},
	))
	defer server.Close()

	client := NewClient(server.URL, "")
	ctx, cancel := context.WithCancel(context.Background())

	result := make(chan error, 1)
	go func() {
		result <- client.doJSONContext(ctx, http.MethodGet, "/", nil, nil)
	}()

	<-started
	cancel()

	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("erro = %v; esperado context.Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("pedido HTTP não foi cancelado")
	}
}

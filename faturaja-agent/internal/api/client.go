package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	BaseURL string
	Token   string
	HTTP    *http.Client
}

type APIError struct {
	StatusCode int
	Retryable  bool
	Message    string
	Cause      error
}

func (e *APIError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Cause)
	}
	return e.Message
}

func (e *APIError) Unwrap() error {
	return e.Cause
}

func IsRetryable(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.Retryable
}

func IsAuthError(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) &&
		(apiErr.StatusCode == http.StatusUnauthorized ||
			apiErr.StatusCode == http.StatusForbidden)
}

func NewClient(baseURL, token string) *Client {
	return &Client{
		BaseURL: strings.TrimRight(baseURL, "/"),
		Token:   token,
		HTTP: &http.Client{
			Timeout: 20 * time.Second,
		},
	}
}

// Mantém compatibilidade com os módulos existentes.
func (c *Client) doJSON(method, path string, body any, result any) error {
	return c.doJSONContext(context.Background(), method, path, body, result)
}

// doJSONContext permite cancelar pedidos HTTP durante o encerramento do agente.
func (c *Client) doJSONContext(
	ctx context.Context,
	method, path string,
	body any,
	result any,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	var reader io.Reader

	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("erro ao serializar pedido: %w", err)
		}
		reader = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		method,
		c.BaseURL+path,
		reader,
	)
	if err != nil {
		return fmt.Errorf("erro ao criar pedido HTTP: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}

	httpClient := c.HTTP
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		// Cancelamento solicitado pelo agente não é uma falha recuperável.
		if ctx.Err() != nil {
			return ctx.Err()
		}

		return &APIError{
			Retryable: true,
			Message:   "erro de comunicação com Laravel",
			Cause:     err,
		}
	}
	defer resp.Body.Close()

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		return &APIError{
			Retryable: true,
			Message:   "erro ao ler resposta de Laravel",
			Cause:     err,
		}
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		retryable := resp.StatusCode == http.StatusRequestTimeout ||
			resp.StatusCode == http.StatusTooManyRequests ||
			resp.StatusCode >= 500

		return &APIError{
			StatusCode: resp.StatusCode,
			Retryable:  retryable,
			Message: fmt.Sprintf(
				"Laravel respondeu HTTP %d: %s",
				resp.StatusCode,
				string(responseBody),
			),
		}
	}

	if result != nil && len(responseBody) > 0 {
		if err := json.Unmarshal(responseBody, result); err != nil {
			return fmt.Errorf("resposta JSON inválida: %w", err)
		}
	}

	return nil
}

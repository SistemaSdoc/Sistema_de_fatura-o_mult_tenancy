package api

import (
	"errors"
	"fmt"
	"testing"
)

func TestIsAuthError(t *testing.T) {
	tests := []struct {
		name string
		code int
		want bool
	}{
		{"unauthorized", 401, true},
		{"forbidden", 403, true},
		{"bad request", 400, false},
		{"not found", 404, false},
		{"server error", 500, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := &APIError{StatusCode: tt.code}
			if got := IsAuthError(err); got != tt.want {
				t.Fatalf("IsAuthError() = %v; want %v", got, tt.want)
			}
		})
	}
}

func TestIsAuthErrorWrapped(t *testing.T) {
	err := fmt.Errorf("heartbeat: %w", &APIError{StatusCode: 401})
	if !IsAuthError(err) {
		t.Fatal("deveria reconhecer APIError 401 encapsulado")
	}

	if IsAuthError(errors.New("erro local")) {
		t.Fatal("não deveria classificar erro local como autenticação")
	}
}

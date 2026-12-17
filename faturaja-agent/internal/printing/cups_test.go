package printing

import "testing"

func TestContainsCompletedRequest(t *testing.T) {
	tests := []struct {
		name      string
		output    string
		requestID string
		want      bool
	}{
		{
			name:      "trabalho encontrado",
			output:    "POS-80-123 isidromanuel 1024 Tue Dec 16 10:00:00 2026",
			requestID: "POS-80-123",
			want:      true,
		},
		{
			name:      "trabalho encontrado em várias linhas",
			output:    "POS-80-122 user 512 date\nPOS-80-123 user 1024 date\n",
			requestID: "POS-80-123",
			want:      true,
		},
		{
			name:      "não aceita identificador parcial",
			output:    "POS-80-1234 user 1024 date",
			requestID: "POS-80-123",
			want:      false,
		},
		{
			name:      "trabalho não encontrado",
			output:    "POS-80-122 user 512 date",
			requestID: "POS-80-123",
			want:      false,
		},
		{
			name:      "resposta vazia",
			output:    "",
			requestID: "POS-80-123",
			want:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := containsCompletedRequest(tt.output, tt.requestID)
			if got != tt.want {
				t.Fatalf("containsCompletedRequest() = %v; esperado %v", got, tt.want)
			}
		})
	}
}

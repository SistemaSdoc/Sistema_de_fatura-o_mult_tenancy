package printing

// PrintResult representa o resultado da submissão de um trabalho
// de impressão, independentemente do sistema operativo ou backend.
type PrintResult struct {
	Started   bool
	RequestID string
	Output    string
}

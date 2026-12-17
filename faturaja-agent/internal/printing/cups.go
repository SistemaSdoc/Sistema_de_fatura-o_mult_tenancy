//go:build linux || darwin

package printing

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

var (
	validQueueName = regexp.MustCompile(`^[a-zA-Z0-9_.-]+$`)
	requestIDRegex = regexp.MustCompile(`(?i)request id is ([^\s]+)`)
)

// SubmitRaw envia dados ESC/POS para uma fila CUPS em modo raw.
// Started indica se o processo lp chegou a iniciar.
// Sucesso significa que o CUPS aceitou o trabalho, não que o papel já foi impresso.
func SubmitRaw(ctx context.Context, queue string, payload []byte) (PrintResult, error) {
	result := PrintResult{}

	queue = strings.TrimSpace(queue)

	if queue == "" || !validQueueName.MatchString(queue) {
		return result, fmt.Errorf("nome da fila CUPS inválido")
	}

	if len(payload) == 0 {
		return result, fmt.Errorf("payload ESC/POS vazio")
	}

	cmd := exec.CommandContext(ctx, "lp", "-d", queue, "-o", "raw")
	cmd.Stdin = bytes.NewReader(payload)
	cmd.Env = append(os.Environ(), "LC_ALL=C")

	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output

	if err := cmd.Start(); err != nil {
		return result, fmt.Errorf("não foi possível iniciar lp: %w", err)
	}

	result.Started = true

	err := cmd.Wait()
	result.Output = strings.TrimSpace(output.String())

	if err != nil {
		return result, fmt.Errorf("CUPS não confirmou a submissão: %w; saída: %s", err, result.Output)
	}

	if match := requestIDRegex.FindStringSubmatch(result.Output); len(match) == 2 {
		result.RequestID = match[1]
	}

	if result.RequestID == "" {
		return result, fmt.Errorf("lp terminou sem devolver o identificador do trabalho; saída: %s", result.Output)
	}

	return result, nil
}

// containsCompletedRequest verifica se o lpstat lista o trabalho como concluído.
func containsCompletedRequest(output, requestID string) bool {
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) > 0 && fields[0] == requestID {
			return true
		}
	}
	return false
}

// WaitForCompletion aguarda o CUPS apresentar o trabalho como concluído.
func WaitForCompletion(ctx context.Context, queue, requestID string) error {
	if queue == "" || !validQueueName.MatchString(queue) || requestID == "" {
		return fmt.Errorf("fila ou identificador CUPS inválido")
	}

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		cmd := exec.CommandContext(ctx, "lpstat", "-W", "completed", "-o", queue)
		cmd.Env = append(os.Environ(), "LC_ALL=C")
		output, err := cmd.CombinedOutput()

		if err == nil && containsCompletedRequest(string(output), requestID) {
			return nil
		}

		select {
		case <-ctx.Done():
			return fmt.Errorf("tempo esgotado aguardando conclusão CUPS %s", requestID)
		case <-ticker.C:
		}
	}
}

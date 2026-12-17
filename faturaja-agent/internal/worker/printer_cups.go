//go:build linux || darwin

package worker

import (
	"context"

	"faturaja-agent/internal/printing"
)

type cupsPrinter struct{}

func defaultPrinter() Printer {
	return cupsPrinter{}
}

func (cupsPrinter) SubmitRaw(
	ctx context.Context,
	queue string,
	payload []byte,
) (printing.PrintResult, error) {
	return printing.SubmitRaw(ctx, queue, payload)
}

func (cupsPrinter) WaitForCompletion(
	ctx context.Context,
	queue string,
	requestID string,
) error {
	return printing.WaitForCompletion(ctx, queue, requestID)
}

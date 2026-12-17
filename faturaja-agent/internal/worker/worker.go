package worker

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"faturaja-agent/internal/api"
	"faturaja-agent/internal/printing"
)

const (
	printTimeout = 90 * time.Second
	failTimeout  = 5 * time.Second
)

type RefreshPrinters func(context.Context) ([]api.ConfiguredPrinter, error)

type Printer interface {
	SubmitRaw(context.Context, string, []byte) (printing.PrintResult, error)
	WaitForCompletion(context.Context, string, string) error
}

func ProcessOne(
	client *api.Client,
	printers []api.ConfiguredPrinter,
	refresh RefreshPrinters,
) (bool, error) {
	return ProcessOneContext(
		context.Background(),
		client,
		printers,
		refresh,
	)
}

func ProcessOneContext(
	ctx context.Context,
	client *api.Client,
	printers []api.ConfiguredPrinter,
	refresh RefreshPrinters,
) (bool, error) {
	return ProcessOneContextWithPrinter(
		ctx,
		client,
		printers,
		refresh,
		defaultPrinter(),
	)
}

func ProcessOneContextWithPrinter(
	ctx context.Context,
	client *api.Client,
	printers []api.ConfiguredPrinter,
	refresh RefreshPrinters,
	printer Printer,
) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}

	if client == nil {
		return false, errors.New("cliente API não configurado")
	}

	if printer == nil {
		return false, errors.New("impressora não configurada")
	}

	job, err := client.ClaimJobContext(ctx)
	if err != nil {
		return false, err
	}

	if job == nil {
		return false, nil
	}

	configured, ok := findPrinter(printers, job.PrinterID)

	if !ok && refresh != nil {
		updated, refreshErr := refresh(ctx)
		if refreshErr != nil {
			failJob(
				client,
				job,
				"not_printed",
				"PRINTER_REFRESH_FAILED",
				refreshErr.Error(),
			)
			return true, refreshErr
		}

		printers = updated
		configured, ok = findPrinter(printers, job.PrinterID)
	}

	if !ok {
		err := fmt.Errorf(
			"impressora %s não encontrada na configuração local",
			job.PrinterID,
		)

		failJob(
			client,
			job,
			"not_printed",
			"PRINTER_NOT_CONFIGURED",
			err.Error(),
		)

		return true, err
	}

	if err := client.StartJobContext(ctx, job.ID, job.LeaseToken); err != nil {
		return true, err
	}

	payload, err := base64.StdEncoding.DecodeString(job.PayloadBase64)
	if err != nil {
		failJob(
			client,
			job,
			"not_printed",
			"INVALID_PRINT_PAYLOAD",
			err.Error(),
		)
		return true, err
	}

	printCtx, cancel := context.WithTimeout(ctx, printTimeout)
	defer cancel()

	result, err := printer.SubmitRaw(
		printCtx,
		configured.Queue,
		payload,
	)
	if err != nil {
		certainty := "not_printed"
		if result.Started {
			certainty = "unknown"
		}

		failJob(
			client,
			job,
			certainty,
			"PRINT_SUBMISSION_FAILED",
			err.Error(),
		)

		return true, err
	}

	if err := printer.WaitForCompletion(
		printCtx,
		configured.Queue,
		result.RequestID,
	); err != nil {
		failJob(
			client,
			job,
			"unknown",
			"PRINT_COMPLETION_UNCONFIRMED",
			err.Error(),
		)

		return true, err
	}

	metadata := map[string]any{
		"queue":      configured.Queue,
		"request_id": result.RequestID,
		"started":    result.Started,
	}

	if err := client.CompleteJobContext(
		ctx,
		job.ID,
		job.LeaseToken,
		metadata,
	); err != nil {
		return true, fmt.Errorf(
			"Impressão submetida, mas Laravel não confirmou o trabalho; não reimprimir automaticamente: %w",
			err,
		)
	}

	return true, nil
}

func findPrinter(
	printers []api.ConfiguredPrinter,
	id string,
) (api.ConfiguredPrinter, bool) {
	for _, printer := range printers {
		if printer.ID == id {
			return printer, true
		}
	}

	return api.ConfiguredPrinter{}, false
}

func failJob(
	client *api.Client,
	job *api.PrintJob,
	certainty string,
	code string,
	message string,
) {
	if client == nil || job == nil {
		return
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		failTimeout,
	)
	defer cancel()

	_ = client.FailJobContext(
		ctx,
		job.ID,
		job.LeaseToken,
		certainty,
		code,
		message,
	)
}

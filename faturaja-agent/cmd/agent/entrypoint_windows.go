//go:build windows

package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"golang.org/x/sys/windows/svc"
)

func main() {
	isService, err := svc.IsWindowsService()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Não foi possível identificar o modo de execução:", err)
		os.Exit(1)
	}

	if isService {
		if err := svc.Run(windowsServiceName, &agentService{}); err != nil {
			fmt.Fprintln(os.Stderr, "Falha no Windows Service:", err)
			os.Exit(1)
		}
		return
	}

	if handled, err := runAdministrativeCommand(os.Args[1:]); handled {
		if err != nil {
			fmt.Fprintln(os.Stderr, "FaturaJá Agent:", err)
			os.Exit(1)
		}
		return
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
	)
	defer stop()

	if err := runAgent(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "FaturaJá Agent:", err)
		os.Exit(1)
	}
}

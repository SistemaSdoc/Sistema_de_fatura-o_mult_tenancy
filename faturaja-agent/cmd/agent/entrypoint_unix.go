//go:build !windows

package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func main() {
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
		syscall.SIGTERM,
	)
	defer stop()

	if err := runAgent(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "FaturaJá Agent:", err)
		os.Exit(1)
	}
}

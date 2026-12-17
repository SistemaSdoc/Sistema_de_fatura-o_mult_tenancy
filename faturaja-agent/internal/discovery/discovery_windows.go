//go:build windows

package discovery

import (
	"context"
	"fmt"
	"os/exec"
	"time"
)

const windowsPrinterQuery = `
$printers = @(Get-CimInstance Win32_Printer |
    Select-Object Name, PortName, PrinterStatus, WorkOffline, Default, Network, Local)
ConvertTo-Json -InputObject $printers -Compress
`

func Discover() ([]Printer, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	cmd := exec.CommandContext(
		ctx,
		"powershell.exe",
		"-NoProfile",
		"-NonInteractive",
		"-ExecutionPolicy", "Bypass",
		"-Command", windowsPrinterQuery,
	)

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("não foi possível consultar o Windows Print Spooler: %w", err)
	}

	printers, err := parseWindowsPrinters(output)
	if err != nil {
		return nil, err
	}

	return printers, nil
}

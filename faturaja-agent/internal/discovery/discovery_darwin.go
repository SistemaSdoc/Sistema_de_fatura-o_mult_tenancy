//go:build darwin

package discovery

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

func runDarwinCUPS(args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "lpstat", args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C", "LANG=C")

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("lpstat %v: %w", args, err)
	}

	return output, nil
}

func Discover() ([]Printer, error) {
	queuesOutput, err := runDarwinCUPS("-e")
	if err != nil {
		return nil, fmt.Errorf("não foi possível listar filas CUPS: %w", err)
	}

	devicesOutput, err := runDarwinCUPS("-v")
	if err != nil {
		return nil, fmt.Errorf("não foi possível consultar dispositivos CUPS: %w", err)
	}

	statusOutput, err := runDarwinCUPS("-p", "-l")
	if err != nil {
		return nil, fmt.Errorf("não foi possível consultar estados CUPS: %w", err)
	}

	acceptingOutput, err := runDarwinCUPS("-a")
	if err != nil {
		return nil, fmt.Errorf("não foi possível consultar aceitação CUPS: %w", err)
	}

	defaultOutput, _ := runDarwinCUPS("-d")

	devices := make(map[string]string)
	scanner := bufio.NewScanner(strings.NewReader(string(devicesOutput)))

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		name, uri, found := strings.Cut(strings.TrimPrefix(line, "device for "), ": ")
		if found && name != line && name != "" && uri != "" {
			devices[name] = uri
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("erro ao ler dispositivos CUPS: %w", err)
	}

	states := make(map[string]string)
	enabled := make(map[string]bool)
	scanner = bufio.NewScanner(strings.NewReader(string(statusOutput)))

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		fields := strings.Fields(line)

		if len(fields) >= 3 && fields[0] == "printer" {
			name := fields[1]
			states[name] = "unknown"

			if len(fields) >= 4 && fields[2] == "is" {
				states[name] = strings.TrimSuffix(fields[3], ".")
			} else if fields[2] == "disabled" {
				states[name] = "disabled"
			}

			if strings.Contains(line, "enabled since ") {
				enabled[name] = true
			}
			if strings.Contains(line, "disabled since ") {
				enabled[name] = false
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("erro ao ler estados CUPS: %w", err)
	}

	accepting := make(map[string]bool)
	scanner = bufio.NewScanner(strings.NewReader(string(acceptingOutput)))

	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) >= 2 {
			accepting[fields[0]] = fields[1] == "accepting"
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("erro ao ler aceitação CUPS: %w", err)
	}

	defaultQueue := ""
	defaultFields := strings.Fields(string(defaultOutput))
	if len(defaultFields) >= 4 {
		defaultQueue = defaultFields[len(defaultFields)-1]
	}

	var printers []Printer
	scanner = bufio.NewScanner(strings.NewReader(string(queuesOutput)))

	for scanner.Scan() {
		name := strings.TrimSpace(scanner.Text())
		if name == "" {
			continue
		}

		uri := devices[name]

		printer := Printer{
			Name:               name,
			URI:                uri,
			ConnectionType:     connectionType(uri),
			Source:             "cups",
			QueueStatus:        states[name],
			Enabled:            enabled[name],
			Accepting:          accepting[name],
			DeviceReachability: "unknown",
			PhysicalDeviceID:   physicalDeviceID(uri, name),
			IsDefault:          name == defaultQueue,
		}

		if printer.ConnectionType == "network" {
			printer.DeviceReachability = checkNetworkReachability(uri)
		}

		printers = append(printers, printer)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("erro ao ler filas CUPS: %w", err)
	}

	return printers, nil
}

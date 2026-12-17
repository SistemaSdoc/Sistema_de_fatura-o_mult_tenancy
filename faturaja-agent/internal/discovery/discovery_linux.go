//go:build linux

package discovery

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type queueState struct {
	Status        string
	Enabled       bool
	Accepting     bool
	StatusMessage string
}

func runCUPS(args ...string) ([]byte, error) {
	cmd := exec.Command("lpstat", args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C", "LANG=C")

	output, err := cmd.Output()
	if err != nil {
		wrapped := fmt.Errorf("lpstat %v: %w", args, err)

		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return nil, retryableError(wrapped)
		}

		return nil, wrapped
	}

	return output, nil
}

func parseDeviceURIs(output string) (map[string]string, error) {
	devices := make(map[string]string)
	scanner := bufio.NewScanner(strings.NewReader(output))

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		const prefix = "device for "

		if !strings.HasPrefix(line, prefix) {
			continue
		}

		entry := strings.TrimPrefix(line, prefix)
		name, uri, found := strings.Cut(entry, ": ")

		if found && strings.TrimSpace(name) != "" && strings.TrimSpace(uri) != "" {
			devices[strings.TrimSpace(name)] = strings.TrimSpace(uri)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("erro ao ler dispositivos CUPS: %w", err)
	}

	return devices, nil
}

func parseQueueStates(output string) (map[string]queueState, error) {
	states := make(map[string]queueState)
	scanner := bufio.NewScanner(strings.NewReader(output))
	currentName := ""

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		fields := strings.Fields(line)

		if len(fields) >= 3 && fields[0] == "printer" {
			currentName = fields[1]
			state := states[currentName]

			switch {
			case len(fields) >= 4 && fields[2] == "is":
				state.Status = strings.TrimSuffix(fields[3], ".")

			case fields[2] == "disabled":
				state.Status = "disabled"

			default:
				state.Status = "unknown"
			}

			if strings.Contains(line, "enabled since ") {
				state.Enabled = true
			}

			if strings.Contains(line, "disabled since ") {
				state.Enabled = false
			}

			if separator := strings.LastIndex(line, " -"); separator >= 0 {
				state.StatusMessage = strings.TrimSpace(line[separator+2:])
			}

			states[currentName] = state
			continue
		}

		if currentName == "" {
			continue
		}

		state := states[currentName]

		if strings.HasPrefix(line, "enabled since ") {
			state.Enabled = true
		}

		if strings.HasPrefix(line, "disabled since ") {
			state.Enabled = false
			state.Status = "disabled"
		}

		if state.Status == "disabled" && state.StatusMessage == "" {
			state.StatusMessage = line
		}

		states[currentName] = state
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("erro ao ler estados CUPS: %w", err)
	}

	return states, nil
}

func parseAccepting(output string, states map[string]queueState) {
	scanner := bufio.NewScanner(strings.NewReader(output))

	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 2 {
			continue
		}

		state := states[fields[0]]
		state.Accepting = fields[1] == "accepting"
		states[fields[0]] = state
	}
}

func parseQueues(output string, devices map[string]string) ([]Printer, error) {
	var printers []Printer
	scanner := bufio.NewScanner(strings.NewReader(output))

	for scanner.Scan() {
		name := strings.TrimSpace(scanner.Text())
		if name == "" {
			continue
		}

		uri := devices[name]

		printers = append(printers, Printer{
			Name:               name,
			URI:                uri,
			ConnectionType:     connectionType(uri),
			Source:             "cups",
			QueueStatus:        "unknown",
			DeviceReachability: "unknown",
			PhysicalDeviceID:   physicalDeviceID(uri, name),
		})
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("erro ao ler filas CUPS: %w", err)
	}

	return printers, nil
}
func Discover() ([]Printer, error) {
	queuesOutput, err := runCUPS("-e")
	if err != nil {
		return nil, fmt.Errorf("não foi possível listar filas: %w", err)
	}

	devicesOutput, err := runCUPS("-v")
	if err != nil {
		return nil, fmt.Errorf("não foi possível consultar dispositivos: %w", err)
	}

	statusOutput, err := runCUPS("-p", "-l")
	if err != nil {
		return nil, fmt.Errorf("não foi possível consultar estados: %w", err)
	}

	acceptingOutput, err := runCUPS("-a")
	if err != nil {
		return nil, fmt.Errorf("não foi possível consultar aceitação: %w", err)
	}

	devices, err := parseDeviceURIs(string(devicesOutput))
	if err != nil {
		return nil, err
	}

	states, err := parseQueueStates(string(statusOutput))
	if err != nil {
		return nil, err
	}

	parseAccepting(string(acceptingOutput), states)

	printers, err := parseQueues(string(queuesOutput), devices)
	if err != nil {
		return nil, err
	}

	for i := range printers {
		state, exists := states[printers[i].Name]
		if exists {
			printers[i].QueueStatus = state.Status
			printers[i].Enabled = state.Enabled
			printers[i].Accepting = state.Accepting
			printers[i].StatusMessage = state.StatusMessage
		}
	}

	// Inventário físico USB do computador onde o agente está instalado.
	usbDevices, err := discoverUSBDevices("/sys/bus/usb/devices")
	if err != nil {
		return nil, fmt.Errorf("não foi possível descobrir dispositivos USB: %w", err)
	}

	for i := range printers {
		switch printers[i].ConnectionType {
		case "usb":
			printers[i].DeviceReachability = matchUSBDevice(
				printers[i].URI,
				usbDevices,
			)
		case "network":
			printers[i].DeviceReachability = checkNetworkReachability(
				printers[i].URI,
			)
		}
	}

	return printers, nil
}

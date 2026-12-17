//go:build windows

package worker

import (
	"context"
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"faturaja-agent/internal/printing"
)

const (
	jobStatusError            = 0x00000002
	jobStatusOffline          = 0x00000020
	jobStatusPaperOut         = 0x00000040
	jobStatusPrinted          = 0x00000080
	jobStatusDeleted          = 0x00000100
	jobStatusBlockedDevQ      = 0x00000200
	jobStatusUserIntervention = 0x00000400
	jobStatusDeleting         = 0x00000004
)

var (
	winspool = syscall.NewLazyDLL("winspool.drv")

	procOpenPrinter      = winspool.NewProc("OpenPrinterW")
	procClosePrinter     = winspool.NewProc("ClosePrinter")
	procStartDocPrinter  = winspool.NewProc("StartDocPrinterW")
	procStartPagePrinter = winspool.NewProc("StartPagePrinter")
	procWritePrinter     = winspool.NewProc("WritePrinter")
	procEndPagePrinter   = winspool.NewProc("EndPagePrinter")
	procEndDocPrinter    = winspool.NewProc("EndDocPrinter")
	procGetJob           = winspool.NewProc("GetJobW")
)

type docInfo1 struct {
	DocumentName *uint16
	OutputFile   *uint16
	DataType     *uint16
}

type systemTime struct {
	Year         uint16
	Month        uint16
	DayOfWeek    uint16
	Day          uint16
	Hour         uint16
	Minute       uint16
	Second       uint16
	Milliseconds uint16
}

type jobInfo1 struct {
	JobID        uint32
	PrinterName  *uint16
	MachineName  *uint16
	UserName     *uint16
	Document     *uint16
	DataType     *uint16
	StatusText   *uint16
	Status       uint32
	Priority     uint32
	Position     uint32
	TotalPages   uint32
	PagesPrinted uint32
	Submitted    systemTime
}

type windowsPrinter struct{}

func defaultPrinter() Printer {
	return windowsPrinter{}
}

func windowsCallError(operation string, err error) error {
	if errno, ok := err.(syscall.Errno); ok && errno != 0 {
		return fmt.Errorf("%s: %w", operation, errno)
	}
	return fmt.Errorf("%s falhou", operation)
}

func openWindowsPrinter(queue string) (syscall.Handle, error) {
	queue = strings.TrimSpace(queue)
	if queue == "" {
		return 0, fmt.Errorf("nome da impressora Windows vazio")
	}

	name, err := syscall.UTF16PtrFromString(queue)
	if err != nil {
		return 0, fmt.Errorf("nome da impressora inválido: %w", err)
	}

	var handle syscall.Handle

	result, _, callErr := procOpenPrinter.Call(
		uintptr(unsafe.Pointer(name)),
		uintptr(unsafe.Pointer(&handle)),
		0,
	)
	runtime.KeepAlive(name)

	if result == 0 {
		return 0, windowsCallError("OpenPrinterW", callErr)
	}

	return handle, nil
}

func closeWindowsPrinter(handle syscall.Handle) {
	procClosePrinter.Call(uintptr(handle))
}

func (windowsPrinter) SubmitRaw(
	ctx context.Context,
	queue string,
	payload []byte,
) (printing.PrintResult, error) {
	result := printing.PrintResult{}

	if err := ctx.Err(); err != nil {
		return result, err
	}

	if len(payload) == 0 {
		return result, fmt.Errorf("payload ESC/POS vazio")
	}

	handle, err := openWindowsPrinter(queue)
	if err != nil {
		return result, err
	}
	defer closeWindowsPrinter(handle)

	documentName, err := syscall.UTF16PtrFromString("FaturaJa ESC/POS")
	if err != nil {
		return result, err
	}

	dataType, err := syscall.UTF16PtrFromString("RAW")
	if err != nil {
		return result, err
	}

	doc := docInfo1{
		DocumentName: documentName,
		DataType:     dataType,
	}

	jobID, _, callErr := procStartDocPrinter.Call(
		uintptr(handle),
		1,
		uintptr(unsafe.Pointer(&doc)),
	)
	runtime.KeepAlive(documentName)
	runtime.KeepAlive(dataType)
	runtime.KeepAlive(&doc)

	if jobID == 0 {
		return result, windowsCallError("StartDocPrinterW", callErr)
	}

	result.Started = true
	result.RequestID = strconv.FormatUint(uint64(jobID), 10)

	pageStarted := false

	pageResult, _, pageErr := procStartPagePrinter.Call(uintptr(handle))
	if pageResult == 0 {
		// O documento já existe no Spooler. Não podemos garantir
		// que não houve processamento parcial.
		procEndDocPrinter.Call(uintptr(handle))
		return result, windowsCallError("StartPagePrinter", pageErr)
	}
	pageStarted = true

	for offset := 0; offset < len(payload); {
		if err := ctx.Err(); err != nil {
			if pageStarted {
				procEndPagePrinter.Call(uintptr(handle))
			}
			procEndDocPrinter.Call(uintptr(handle))
			return result, fmt.Errorf("envio RAW interrompido: %w", err)
		}

		end := offset + 1024*1024
		if end > len(payload) {
			end = len(payload)
		}

		chunk := payload[offset:end]
		var written uint32

		writeResult, _, writeErr := procWritePrinter.Call(
			uintptr(handle),
			uintptr(unsafe.Pointer(&chunk[0])),
			uintptr(uint32(len(chunk))),
			uintptr(unsafe.Pointer(&written)),
		)
		runtime.KeepAlive(chunk)

		if writeResult == 0 {
			if pageStarted {
				procEndPagePrinter.Call(uintptr(handle))
			}
			procEndDocPrinter.Call(uintptr(handle))
			return result, windowsCallError("WritePrinter", writeErr)
		}

		if written == 0 || int(written) > len(chunk) {
			if pageStarted {
				procEndPagePrinter.Call(uintptr(handle))
			}
			procEndDocPrinter.Call(uintptr(handle))
			return result, fmt.Errorf("WritePrinter devolveu quantidade de bytes inválida")
		}

		offset += int(written)
	}

	endPageResult, _, endPageErr := procEndPagePrinter.Call(uintptr(handle))
	pageStarted = false

	if endPageResult == 0 {
		procEndDocPrinter.Call(uintptr(handle))
		return result, windowsCallError("EndPagePrinter", endPageErr)
	}

	endDocResult, _, endDocErr := procEndDocPrinter.Call(uintptr(handle))
	if endDocResult == 0 {
		return result, windowsCallError("EndDocPrinter", endDocErr)
	}

	result.Output = "Trabalho RAW submetido ao Windows Print Spooler"
	return result, nil
}

func (windowsPrinter) WaitForCompletion(
	ctx context.Context,
	queue string,
	requestID string,
) error {
	jobID, err := strconv.ParseUint(strings.TrimSpace(requestID), 10, 32)
	if err != nil || jobID == 0 {
		return fmt.Errorf("identificador de trabalho Windows inválido")
	}

	handle, err := openWindowsPrinter(queue)
	if err != nil {
		return err
	}
	defer closeWindowsPrinter(handle)

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf(
				"confirmação do trabalho Windows %s não obtida: %w",
				requestID,
				err,
			)
		}

		buffer := make([]byte, 64*1024)
		var needed uint32
		var ok uintptr
		var callErr error

		for attempt := 0; attempt < 2; attempt++ {
			needed = 0

			ok, _, callErr = procGetJob.Call(
				uintptr(handle),
				uintptr(uint32(jobID)),
				1,
				uintptr(unsafe.Pointer(&buffer[0])),
				uintptr(uint32(len(buffer))),
				uintptr(unsafe.Pointer(&needed)),
			)
			runtime.KeepAlive(buffer)

			if ok != 0 {
				break
			}

			if attempt == 0 && needed > uint32(len(buffer)) {
				if needed > 1024*1024 {
					return fmt.Errorf(
						"GetJobW solicitou um buffer excessivo: %d bytes",
						needed,
					)
				}

				buffer = make([]byte, needed)
				continue
			}

			return fmt.Errorf(
				"não foi possível confirmar o trabalho Windows %s: %w",
				requestID,
				windowsCallError("GetJobW", callErr),
			)
		}

		if ok == 0 {
			return fmt.Errorf("GetJobW não devolveu informação do trabalho")
		}

		if needed > uint32(len(buffer)) {
			return fmt.Errorf(
				"GetJobW devolveu informação incompleta: necessários %d bytes",
				needed,
			)
		}

		info := (*jobInfo1)(unsafe.Pointer(&buffer[0]))
		status := info.Status

		if status&jobStatusPrinted != 0 {
			return nil
		}

		if status&(jobStatusDeleted|jobStatusDeleting) != 0 {
			return fmt.Errorf(
				"trabalho Windows %s removido antes da confirmação",
				requestID,
			)
		}

		if status&(jobStatusError|jobStatusOffline|jobStatusPaperOut|
			jobStatusBlockedDevQ|jobStatusUserIntervention) != 0 {
			return fmt.Errorf(
				"trabalho Windows %s apresenta erro no Spooler (status 0x%08X)",
				requestID,
				status,
			)
		}

		select {
		case <-ctx.Done():
			return fmt.Errorf(
				"tempo esgotado aguardando trabalho Windows %s: %w",
				requestID,
				ctx.Err(),
			)
		case <-ticker.C:
		}
	}
}

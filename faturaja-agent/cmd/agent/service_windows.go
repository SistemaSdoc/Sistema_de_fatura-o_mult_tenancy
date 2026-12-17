//go:build windows

package main

import (
	"context"

	"golang.org/x/sys/windows/svc"
)

const windowsServiceName = "FaturaJaAgent"

type agentService struct{}

func (s *agentService) Execute(
	args []string,
	requests <-chan svc.ChangeRequest,
	statuses chan<- svc.Status,
) (bool, uint32) {
	statuses <- svc.Status{
		State:      svc.StartPending,
		CheckPoint: 1,
		WaitHint:   10_000,
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)

	go func() {
		done <- runAgent(ctx)
	}()

	statuses <- svc.Status{
		State:   svc.Running,
		Accepts: svc.AcceptStop | svc.AcceptShutdown,
	}

	stopAndWait := func() (bool, uint32) {
		statuses <- svc.Status{
			State:      svc.StopPending,
			CheckPoint: 1,
			WaitHint:   30_000,
		}

		cancel()

		if err := <-done; err != nil {
			statuses <- svc.Status{State: svc.Stopped}
			return false, 1
		}

		statuses <- svc.Status{State: svc.Stopped}
		return false, 0
	}

	for {
		select {
		case err := <-done:
			statuses <- svc.Status{State: svc.Stopped}
			if err != nil {
				return false, 1
			}
			return false, 0

		case request, ok := <-requests:
			if !ok {
				return stopAndWait()
			}

			switch request.Cmd {
			case svc.Interrogate:
				statuses <- request.CurrentStatus

			case svc.Stop, svc.Shutdown:
				return stopAndWait()
			}
		}
	}
}

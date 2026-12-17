package discovery

import "errors"

type RetryableError struct {
	Cause error
}

func (e *RetryableError) Error() string {
	if e == nil || e.Cause == nil {
		return "erro recuperável de descoberta"
	}
	return e.Cause.Error()
}

func (e *RetryableError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

func IsRetryable(err error) bool {
	var target *RetryableError
	return errors.As(err, &target)
}

func retryableError(err error) error {
	if err == nil {
		return nil
	}
	return &RetryableError{Cause: err}
}

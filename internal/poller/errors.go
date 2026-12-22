package poller

import (
	"errors"
	"fmt"
	"net"
	"net/http"
)

func classifyHTTPStatus(status int) (class string, retryable bool) {
	switch {
	case status == http.StatusUnauthorized:
		return "auth", false
	case status == http.StatusForbidden:
		return "client", false
	case status == http.StatusBadRequest, status == http.StatusNotFound, status == http.StatusUnprocessableEntity:
		return "client", false
	case status == http.StatusTooManyRequests:
		return "rate_limit", true
	case status == http.StatusRequestTimeout:
		return "transient", true
	case status >= 500:
		return "transient", true
	default:
		return "client", false
	}
}

func newPollerHTTPError(status int, msg string) *PollerError {
	class, retry := classifyHTTPStatus(status)
	return &PollerError{
		ErrorClass: class,
		HTTPStatus: status,
		Retryable:  retry,
		Message:    msg,
	}
}

func newPollerNetworkError(err error) *PollerError {
	return &PollerError{
		ErrorClass: "network",
		HTTPStatus: 0,
		Retryable:  true,
		Message:    fmt.Sprintf("telemetry request failed: %v", err),
	}
}

func asPollerError(err error) (*PollerError, bool) {
	var pe *PollerError
	if errors.As(err, &pe) {
		return pe, true
	}
	return nil, false
}

func isNetErr(err error) bool {
	var ne net.Error
	return errors.As(err, &ne)
}
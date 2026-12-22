package dispatcher

import "net/http"

func retryableStatus(code int) bool {
	if code == http.StatusRequestTimeout || code == http.StatusTooManyRequests {
		return true
	}
	return code >= 500
}

func permanentClientStatus(code int) bool {
	if code >= 400 && code < 500 && !retryableStatus(code) {
		return true
	}
	return false
}
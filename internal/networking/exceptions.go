package networking

import "fmt"

// HTTPError — ошибка HTTP >= 400 (аналог yt_dlp/networking/exceptions.py:HTTPError).
type HTTPError struct {
	StatusCode int
	URL        string
	Reason     string
}

func (e *HTTPError) Error() string {
	if e.Reason != "" {
		return fmt.Sprintf("HTTP %d (%s): %s", e.StatusCode, e.Reason, e.URL)
	}
	return fmt.Sprintf("HTTP %d: %s", e.StatusCode, e.URL)
}

// TransportError — сетевая ошибка соединения/таймаута/TLS.
type TransportError struct {
	URL string
	Err error
}

func (e *TransportError) Error() string {
	return fmt.Sprintf("ошибка сети для %s: %v", e.URL, e.Err)
}

func (e *TransportError) Unwrap() error { return e.Err }

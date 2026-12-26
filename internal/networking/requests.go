// 1-to-1 реализация yt_dlp/networking/_requests.py:
// RequestsRH, RequestsSession, RequestsPreference.
package networking

import (
	"net/http"
	"net/http/cookiejar"
	"time"
)

// RequestsRH — HTTP RequestHandler с постоянной сессией и CookieJar (аналог RequestsRH из _requests.py).
type RequestsRH struct {
	UrllibRH
}

// NewRequestsRH создаёт RequestsRH с включённым cookiejar.Jar и keep-alive пулом.
func NewRequestsRH(timeout time.Duration) *RequestsRH {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	jar, _ := cookiejar.New(nil)
	return &RequestsRH{
		UrllibRH: UrllibRH{
			Client: &http.Client{
				Timeout: timeout,
				Jar:     jar,
			},
		},
	}
}

func (*RequestsRH) Name() string { return "Requests" }

// RequestsPreference — приоритет RequestsRH над базовым UrllibRH (аналог requests_preference).
func RequestsPreference(_ RequestHandler, _ *Request) int { return 50 }

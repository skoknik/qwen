// Package networking — 1-to-1 аналог yt_dlp/networking/ (common, exceptions, impersonate).
package networking

import (
	"io"
	"net/http"
	"net/url"
)

// Request представляет унифицированный HTTP-запрос (аналог yt_dlp/networking/common.py:Request).
type Request struct {
	URL     string
	Method  string
	Headers map[string]string
	Body    io.Reader
	Proxy   string
}

// Response представляет унифицированный HTTP-ответ.
type Response struct {
	URL        string
	StatusCode int
	Headers    http.Header
	Body       io.ReadCloser
}

// RequestHandler — интерфейс сетевого бэкенда (аналог RequestHandler в yt-dlp).
type RequestHandler interface {
	Name() string
	Send(req *Request) (*Response, error)
}

// NormalizeURL приводит схему и кодирование URL к каноническому виду.
func NormalizeURL(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	if u.Scheme == "" {
		u.Scheme = "https"
	}
	return u.String(), nil
}

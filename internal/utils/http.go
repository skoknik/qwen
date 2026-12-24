// Package utils — HTTP-клиент, парсинг JS-объектов, мелкие хелперы.
package utils

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

// DefaultUserAgent — как в большинстве IE yt-dlp по умолчанию.
const DefaultUserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0 Safari/537.36"

// Client — HTTP-клиент с заголовками и ретраями.
type Client struct {
	C       *http.Client
	UA      string
	Cookies []*http.Cookie
	Retries int
}

// NewClient создаёт клиент с дефолтами.
func NewClient() *Client {
	return &Client{
		C:       &http.Client{Timeout: 60 * time.Second},
		UA:      DefaultUserAgent,
		Retries: 3,
	}
}

// RequestOpts — параметры одного запроса.
type RequestOpts struct {
	Headers map[string]string
	Body    io.Reader
	Method  string
}

// Do выполняет запрос с повторными попытками при сетевых ошибках/5xx.
func (c *Client) Do(url string, opts *RequestOpts) (*http.Response, error) {
	if opts == nil {
		opts = &RequestOpts{}
	}
	method := opts.Method
	if method == "" {
		method = "GET"
	}
	var lastErr error
	for attempt := 0; attempt < c.Retries; attempt++ {
		req, err := http.NewRequest(method, url, opts.Body)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", c.UA)
		req.Header.Set("Accept-Language", "en-US,en;q=0.9")
		for _, ck := range c.Cookies {
			req.AddCookie(ck)
		}
		for k, v := range opts.Headers {
			req.Header.Set(k, v)
		}
		resp, err := c.C.Do(req)
		if err != nil {
			lastErr = err
			time.Sleep(time.Duration(attempt+1) * time.Second)
			continue
		}
		if resp.StatusCode >= 500 {
			resp.Body.Close()
			lastErr = fmt.Errorf("HTTP %d для %s", resp.StatusCode, url)
			time.Sleep(time.Duration(attempt+1) * time.Second)
			continue
		}
		return resp, nil
	}
	return nil, lastErr
}

// Get читает тело ответа целиком.
func (c *Client) Get(url string, headers map[string]string) ([]byte, error) {
	resp, err := c.Do(url, &RequestOpts{Headers: headers})
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d для %s", resp.StatusCode, url)
	}
	return io.ReadAll(resp.Body)
}

// JSON отправляет POST с JSON-телом и возвращает ответ.
func (c *Client) PostJSON(url string, body io.Reader) (*http.Response, error) {
	return c.Do(url, &RequestOpts{
		Method:  "POST",
		Body:    body,
		Headers: map[string]string{"Content-Type": "application/json"},
	})
}

// DoWithHeaders выполняет запрос с произвольными заголовками и телом,
// возвращая ответ (вызывающий закрывает Body). Используется InnerTube API.
func (c *Client) DoWithHeaders(method, rawURL string, body io.Reader, headers map[string]string) (*http.Response, error) {
	var lastErr error
	for attempt := 0; attempt < c.Retries; attempt++ {
		req, err := http.NewRequest(method, rawURL, body)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", c.UA)
		for _, ck := range c.Cookies {
			req.AddCookie(ck)
		}
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		resp, err := c.C.Do(req)
		if err != nil {
			lastErr = err
			time.Sleep(time.Duration(attempt+1) * time.Second)
			continue
		}
		if resp.StatusCode >= 500 {
			resp.Body.Close()
			lastErr = fmt.Errorf("HTTP %d для %s", resp.StatusCode, rawURL)
			time.Sleep(time.Duration(attempt+1) * time.Second)
			continue
		}
		return resp, nil
	}
	return nil, lastErr
}

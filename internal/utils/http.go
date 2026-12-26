// Package utils — HTTP-клиент, куки, архив загрузок, парсинг и шаблоны имён.
package utils

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// DefaultUserAgent — User-Agent по умолчанию (как в большинстве IE yt-dlp).
const DefaultUserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36"

// Client — HTTP-клиент с заголовками, прокси, куками и повторными попытками.
type Client struct {
	C       *http.Client
	UA      string
	Cookies []*http.Cookie
	Headers map[string]string
	Retries int
}

// NewClient создаёт клиент с дефолтными настройками.
func NewClient() *Client {
	return &Client{
		C:       &http.Client{Timeout: 60 * time.Second},
		UA:      DefaultUserAgent,
		Headers: map[string]string{},
		Retries: 3,
	}
}

// SetProxy настраивает HTTP/HTTPS/SOCKS-совместимый URL прокси на транспорте клиента.
func (c *Client) SetProxy(rawProxy string) error {
	if rawProxy == "" {
		return nil
	}
	pu, err := url.Parse(rawProxy)
	if err != nil {
		return fmt.Errorf("некорректный URL прокси %q: %w", rawProxy, err)
	}
	var tr *http.Transport
	if existing, ok := c.C.Transport.(*http.Transport); ok && existing != nil {
		tr = existing.Clone()
	} else {
		tr = http.DefaultTransport.(*http.Transport).Clone()
	}
	tr.Proxy = http.ProxyURL(pu)
	c.C.Transport = tr
	return nil
}

// RequestOpts — параметры одного HTTP-запроса.
type RequestOpts struct {
	Ctx     context.Context
	Headers map[string]string
	Body    io.Reader
	Method  string
}

// Do выполняет запрос с повторными попытками при сетевых ошибках, 429 и 5xx.
func (c *Client) Do(rawURL string, opts *RequestOpts) (*http.Response, error) {
	if opts == nil {
		opts = &RequestOpts{}
	}
	method := opts.Method
	if method == "" {
		method = http.MethodGet
	}
	ctx := opts.Ctx
	if ctx == nil {
		ctx = context.Background()
	}

	// Буферизуем тело, чтобы безопасно переотправлять при ретраях.
	var bodyBytes []byte
	if opts.Body != nil {
		b, err := io.ReadAll(opts.Body)
		if err != nil {
			return nil, err
		}
		bodyBytes = b
	}

	retries := c.Retries
	if retries < 1 {
		retries = 1
	}

	var lastErr error
	for attempt := 0; attempt < retries; attempt++ {
		var bodyReader io.Reader
		if bodyBytes != nil {
			bodyReader = bytes.NewReader(bodyBytes)
		}
		req, err := http.NewRequestWithContext(ctx, method, rawURL, bodyReader)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", c.UA)
		req.Header.Set("Accept-Language", "en-US,en;q=0.9")
		for k, v := range c.Headers {
			req.Header.Set(k, v)
		}
		for _, ck := range c.Cookies {
			req.AddCookie(ck)
		}
		for k, v := range opts.Headers {
			req.Header.Set(k, v)
		}

		resp, err := c.C.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			lastErr = err
			sleepCtx(ctx, time.Duration(attempt+1)*time.Second)
			continue
		}
		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
			resp.Body.Close()
			lastErr = fmt.Errorf("HTTP %d для %s", resp.StatusCode, rawURL)
			sleepCtx(ctx, time.Duration(attempt+1)*time.Second)
			continue
		}
		return resp, nil
	}
	return nil, lastErr
}

// Get скачивает тело GET-запроса целиком.
func (c *Client) Get(rawURL string, headers map[string]string) ([]byte, error) {
	return c.GetContext(context.Background(), rawURL, headers)
}

// GetContext скачивает тело GET-запроса целиком с поддержкой context.Context.
func (c *Client) GetContext(ctx context.Context, rawURL string, headers map[string]string) ([]byte, error) {
	resp, err := c.Do(rawURL, &RequestOpts{Ctx: ctx, Headers: headers})
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d для %s", resp.StatusCode, rawURL)
	}
	return io.ReadAll(resp.Body)
}

// PostJSON отправляет POST-запрос с JSON-телом.
func (c *Client) PostJSON(rawURL string, body io.Reader) (*http.Response, error) {
	return c.Do(rawURL, &RequestOpts{
		Method:  http.MethodPost,
		Body:    body,
		Headers: map[string]string{"Content-Type": "application/json"},
	})
}

// DoWithHeaders выполняет запрос с произвольными заголовками и телом
// (вызывающий закрывает resp.Body). Используется InnerTube и GraphQL API.
func (c *Client) DoWithHeaders(method, rawURL string, body io.Reader, headers map[string]string) (*http.Response, error) {
	return c.Do(rawURL, &RequestOpts{
		Method:  method,
		Body:    body,
		Headers: headers,
	})
}

func sleepCtx(ctx context.Context, d time.Duration) {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
	case <-t.C:
	}
}

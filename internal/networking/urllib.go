// 1-to-1 реализация yt_dlp/networking/_urllib.py:
// UrllibRH, UrllibResponseAdapter, SupportedEncodings.
package networking

import (
	"fmt"
	"net/http"
	"time"
)

// SupportedEncodings — список поддерживаемых Content-Encoding (аналог SUPPORTED_ENCODINGS).
var SupportedEncodings = []string{"gzip", "deflate"}

// UrllibRH — базовый HTTP RequestHandler на чистом Go net/http (аналог UrllibRH из _urllib.py).
type UrllibRH struct {
	Client *http.Client
}

// NewUrllibRH создаёт стандартный UrllibRH.
func NewUrllibRH(timeout time.Duration) *UrllibRH {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	return &UrllibRH{Client: &http.Client{Timeout: timeout}}
}

func (*UrllibRH) Name() string { return "Urllib" }

// Send выполняет HTTP-запрос через net/http и адаптирует ответ в Response.
func (rh *UrllibRH) Send(req *Request) (*Response, error) {
	if req == nil {
		return nil, fmt.Errorf("urllib: nil request")
	}
	method := req.Method
	if method == "" {
		method = http.MethodGet
	}
	hreq, err := http.NewRequest(method, req.URL, req.Body)
	if err != nil {
		return nil, err
	}
	for k, v := range req.Headers {
		hreq.Header.Set(k, v)
	}
	client := rh.Client
	if client == nil {
		client = http.DefaultClient
	}
	if req.Proxy != "" {
		tr := http.DefaultTransport.(*http.Transport).Clone()
		if err := ConfigureTransportProxy(tr, req.Proxy); err != nil {
			return nil, err
		}
		cCopy := *client
		cCopy.Transport = tr
		client = &cCopy
	}
	resp, err := client.Do(hreq)
	if err != nil {
		return nil, err
	}
	return UrllibResponseAdapter(resp), nil
}

// UrllibResponseAdapter преобразует *http.Response в унифицированный *Response.
func UrllibResponseAdapter(resp *http.Response) *Response {
	u := ""
	if resp.Request != nil && resp.Request.URL != nil {
		u = resp.Request.URL.String()
	}
	return &Response{
		URL:        u,
		StatusCode: resp.StatusCode,
		Headers:    resp.Header,
		Body:       resp.Body,
	}
}

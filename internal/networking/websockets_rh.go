// 1-to-1 реализация yt_dlp/networking/_websockets.py:
// WebsocketsRH — RequestHandler для ws:// и wss:// соединений поверх pure-Go RFC 6455 клиента.
package networking

import (
	"context"
	"fmt"
	"net/http"
	"strings"
)

// WebsocketsRH — 1-to-1 аналог WebsocketsRH из yt_dlp/networking/_websockets.py.
type WebsocketsRH struct{}

func (*WebsocketsRH) Name() string { return "websockets" }

// Supports проверяет, относится ли URL к схеме ws:// или wss://.
func (*WebsocketsRH) Supports(rawURL string) bool {
	low := strings.ToLower(strings.TrimSpace(rawURL))
	return strings.HasPrefix(low, "ws://") || strings.HasPrefix(low, "wss://")
}

// Dial открывает WebSocket-соединение через pure-Go DialWebSocket.
func (*WebsocketsRH) Dial(ctx context.Context, req *Request) (*WSConn, error) {
	if req == nil {
		return nil, fmt.Errorf("websockets: nil request")
	}
	return DialWebSocket(ctx, req.URL, req.Headers)
}

// Send реализует интерфейс RequestHandler для проверки подключения WebSocket.
func (rh *WebsocketsRH) Send(req *Request) (*Response, error) {
	conn, err := rh.Dial(context.Background(), req)
	if err != nil {
		return nil, err
	}
	_ = conn.Close()
	return &Response{
		URL:        req.URL,
		StatusCode: http.StatusSwitchingProtocols,
		Headers:    http.Header{},
	}, nil
}

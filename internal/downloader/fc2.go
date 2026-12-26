// Загрузчик FC2 Live с WebSocket heartbeat (1-to-1 аналог yt_dlp/downloader/fc2.py).
package downloader

import (
	"context"
	"time"

	"github.com/godl/godl/internal/networking"
)

// FC2LiveOpts описывает параметры WebSocket-контроля сессии FC2 Live.
type FC2LiveOpts struct {
	ControlWSURL      string
	HeartbeatInterval time.Duration
	HeartbeatPayload  string
}

// DownloadFC2Live удерживает контрольный WebSocket heartbeat во время загрузки HLS-потока FC2.
func (d *Downloader) DownloadFC2Live(ctx context.Context, playlistURL, dest string, headers map[string]string, opts *FC2LiveOpts, onProgress ProgressFn) (int64, error) {
	hbCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	if opts != nil && opts.ControlWSURL != "" {
		interval := opts.HeartbeatInterval
		if interval <= 0 {
			interval = 30 * time.Second
		}
		payload := opts.HeartbeatPayload
		if payload == "" {
			payload = `{"name":"heartbeat","arguments":{},"id":1}`
		}
		go func() {
			conn, err := networking.DialWebSocket(hbCtx, opts.ControlWSURL, headers)
			if err != nil {
				return
			}
			defer conn.Close()
			ticker := time.NewTicker(interval)
			defer ticker.Stop()
			for {
				select {
				case <-hbCtx.Done():
					return
				case <-ticker.C:
					_ = conn.WriteFrame(networking.WSOpText, []byte(payload))
				}
			}
		}()
	}

	return d.DownloadHLS(ctx, playlistURL, dest, headers, onProgress)
}

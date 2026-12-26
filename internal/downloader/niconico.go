// Загрузчик Niconico Live/DMC с heartbeat-поддержанием сессии (1-to-1 аналог yt_dlp/downloader/niconico.py).
package downloader

import (
	"bytes"
	"context"
	"net/http"
	"time"
)

// NiconicoHeartbeatOpts описывает параметры поддержания DMC-сессии Niconico.
type NiconicoHeartbeatOpts struct {
	HeartbeatURL string
	Payload      []byte
	Interval     time.Duration
}

// DownloadNiconico запускает фоновый POST heartbeat во время скачивания потока Niconico.
func (d *Downloader) DownloadNiconico(ctx context.Context, streamURL, dest string, headers map[string]string, hb *NiconicoHeartbeatOpts, onProgress ProgressFn) (int64, error) {
	hbCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	if hb != nil && hb.HeartbeatURL != "" {
		interval := hb.Interval
		if interval <= 0 {
			interval = 30 * time.Second
		}
		go func() {
			ticker := time.NewTicker(interval)
			defer ticker.Stop()
			for {
				select {
				case <-hbCtx.Done():
					return
				case <-ticker.C:
					resp, err := d.Client.DoWithHeaders(http.MethodPost, hb.HeartbeatURL, bytes.NewReader(hb.Payload), map[string]string{
						"Content-Type": "application/json",
					})
					if err == nil && resp != nil {
						resp.Body.Close()
					}
				}
			}
		}()
	}

	if DetectProtocol(streamURL, "") == "m3u8" {
		return d.DownloadHLS(ctx, streamURL, dest, headers, onProgress)
	}
	return d.DownloadContext(ctx, streamURL, dest, headers, onProgress)
}

// Загрузчик BunnyCDN HLS с периодическим ping-запросом (1-to-1 аналог yt_dlp/downloader/bunnycdn.py).
package downloader

import (
	"context"
	"time"
)

// BunnyCDNOpts описывает параметры keep-alive пинга BunnyCDN.
type BunnyCDNOpts struct {
	PingURL      string
	PingInterval time.Duration
	PingHeaders  map[string]string
}

// DownloadBunnyCDN запускает фоновый ping-тик во время скачивания HLS-потока BunnyCDN.
func (d *Downloader) DownloadBunnyCDN(ctx context.Context, playlistURL, dest string, headers map[string]string, opts *BunnyCDNOpts, onProgress ProgressFn) (int64, error) {
	pingCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	if opts != nil && opts.PingURL != "" {
		interval := opts.PingInterval
		if interval <= 0 {
			interval = 4 * time.Second
		}
		go func() {
			ticker := time.NewTicker(interval)
			defer ticker.Stop()
			for {
				_, _ = d.Client.GetContext(pingCtx, opts.PingURL, opts.PingHeaders)
				select {
				case <-pingCtx.Done():
					return
				case <-ticker.C:
				}
			}
		}()
	}

	return d.DownloadHLS(ctx, playlistURL, dest, headers, onProgress)
}

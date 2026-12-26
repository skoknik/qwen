// Загрузчик SOOP (ранее AfreecaTV) HLS (1-to-1 аналог yt_dlp/downloader/soop.py).
package downloader

import (
	"context"
	"fmt"
	"strings"
)

// DownloadSOOP скачивает HLS-поток SOOP/AfreecaTV с обязательными заголовками Referer/Origin.
func (d *Downloader) DownloadSOOP(ctx context.Context, playlistURL, dest string, headers map[string]string, onProgress ProgressFn) (int64, error) {
	if strings.TrimSpace(playlistURL) == "" {
		return 0, fmt.Errorf("soop: пустой URL плейлиста")
	}
	merged := map[string]string{
		"Referer": "https://play.sooplive.co.kr/",
		"Origin":  "https://play.sooplive.co.kr",
	}
	for k, v := range headers {
		merged[k] = v
	}
	return d.DownloadHLS(ctx, playlistURL, dest, merged, onProgress)
}

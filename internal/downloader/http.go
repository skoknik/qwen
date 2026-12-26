// HTTPDownloader реализует интерфейс FileDownloader поверх Downloader
// (1-to-1 аналог yt_dlp/downloader/http.py).
package downloader

import (
	"context"

	"github.com/godl/godl/internal/utils"
)

// HTTPDownloader скачивает одиночный HTTP/HTTPS поток с поддержкой Range resume и rate limit.
type HTTPDownloader struct {
	Base *Downloader
}

// NewHTTP создаёт HTTPDownloader.
func NewHTTP(c *utils.Client) *HTTPDownloader {
	return &HTTPDownloader{Base: New(c)}
}

// Name возвращает имя загрузчика.
func (h *HTTPDownloader) Name() string { return "http" }

// DownloadFile реализует FileDownloader.
func (h *HTTPDownloader) DownloadFile(ctx context.Context, rawURL, dest string, opts *DownloadOpts) (int64, error) {
	dl := h.Base
	if dl == nil {
		dl = New(utils.NewClient())
	}
	var headers map[string]string
	var prog ProgressFn
	if opts != nil {
		headers = opts.Headers
		prog = opts.OnProgress
		if opts.NoResume {
			dl.NoResume = true
		}
		if opts.RateLimit > 0 {
			dl.RateLimit = opts.RateLimit
		}
	}
	return dl.DownloadContext(ctx, rawURL, dest, headers, prog)
}

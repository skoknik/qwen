// Package downloader — общие интерфейсы и утилиты загрузчиков (1-to-1 аналог yt_dlp/downloader/common.py).
package downloader

import (
	"context"
	"fmt"
	"strings"
)

// DownloadOpts задаёт параметры загрузки одного медиапотока.
type DownloadOpts struct {
	Headers             map[string]string
	NoResume            bool
	RateLimit           int64
	ConcurrentFragments int
	Retries             int
	OnProgress          ProgressFn
}

// FileDownloader — базовый интерфейс всех загрузчиков (HTTP, HLS, DASH, External),
// соответствует FileDownloader из yt_dlp/downloader/common.py.
type FileDownloader interface {
	Name() string
	DownloadFile(ctx context.Context, rawURL, dest string, opts *DownloadOpts) (int64, error)
}

// FormatETA форматирует оставшееся время в вид MM:SS или HH:MM:SS.
func FormatETA(remainingBytes int64, speed float64) string {
	if remainingBytes <= 0 || speed <= 0 {
		return "--:--"
	}
	sec := int64(float64(remainingBytes) / speed)
	if sec < 0 {
		sec = 0
	}
	h := sec / 3600
	m := (sec % 3600) / 60
	s := sec % 60
	if h > 0 {
		return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%02d:%02d", m, s)
}

// FormatSpeed форматирует скорость скачивания в человекочитаемую строку.
func FormatSpeed(bytesPerSec float64) string {
	if bytesPerSec <= 0 {
		return "Unknown B/s"
	}
	return HumanSize(int64(bytesPerSec)) + "/s"
}

// DetectProtocol определяет протокол потока по явному полю или расширению URL.
func DetectProtocol(rawURL, protocol string) string {
	p := strings.ToLower(strings.TrimSpace(protocol))
	switch p {
	case "m3u8", "m3u8_native", "hls":
		return "m3u8"
	case "http_dash_segments", "dash", "mpd":
		return "dash"
	case "http", "https":
		return "http"
	}
	low := strings.ToLower(rawURL)
	if idx := strings.IndexByte(low, '?'); idx >= 0 {
		low = low[:idx]
	}
	switch {
	case strings.HasSuffix(low, ".m3u8"):
		return "m3u8"
	case strings.HasSuffix(low, ".mpd"):
		return "dash"
	default:
		return "http"
	}
}

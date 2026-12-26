package utils

import "fmt"

// FormatETA форматирует оставшееся время загрузки в MM:SS или HH:MM:SS
// (аналог yt_dlp/utils/progress.py).
func FormatETA(done, total int64, speedBytesPerSec float64) string {
	if total <= 0 || speedBytesPerSec <= 0 || done >= total {
		return "--:--"
	}
	rem := int(float64(total-done) / speedBytesPerSec)
	h := rem / 3600
	m := (rem % 3600) / 60
	s := rem % 60
	if h > 0 {
		return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%02d:%02d", m, s)
}

// 1-to-1 реализация yt_dlp/utils/_deprecated.py:
// совместимые хелперы имён и форматирования байтов из прежних версий yt-dlp.
package utils

import (
	"fmt"
	"path"
	"strings"
)

// EncodeFilename возвращает имя файла в UTF-8 байтах (аналог encodeFilename).
func EncodeFilename(s string) []byte { return []byte(s) }

// DecodeFilename декодирует UTF-8 байты в строку имени файла (аналог decodeFilename).
func DecodeFilename(b []byte) string { return string(b) }

// DetermineExt извлекает расширение медиафайла из URL (аналог determine_ext).
func DetermineExt(rawURL, defaultExt string) string {
	if defaultExt == "" {
		defaultExt = "unknown_video"
	}
	u := rawURL
	if idx := strings.IndexAny(u, "?#"); idx >= 0 {
		u = u[:idx]
	}
	ext := strings.TrimPrefix(strings.ToLower(path.Ext(u)), ".")
	if ext == "" || len(ext) > 10 {
		return defaultExt
	}
	return ext
}

// FormatBytes форматирует размер в байтах в человекочитаемую строку (аналог format_bytes).
func FormatBytes(n int64) string {
	if n < 0 {
		return "N/A"
	}
	const unit = 1024.0
	f := float64(n)
	for _, suffix := range []string{"B", "KiB", "MiB", "GiB", "TiB"} {
		if f < unit || suffix == "TiB" {
			return fmt.Sprintf("%.2f%s", f, suffix)
		}
		f /= unit
	}
	return fmt.Sprintf("%dB", n)
}

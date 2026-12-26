// Package version — 1-to-1 аналог yt_dlp/version.py:
// метаданные релиза, канала обновлений, происхождения и коммита сборки.
package version

import "fmt"

const (
	// Version — текущая версия godl (семантическая + совместимость с yt-dlp).
	Version = "0.4.0"

	// Channel — канал обновлений (stable / nightly / master).
	Channel = "stable"

	// Origin — исходный репозиторий проекта.
	Origin = "github.com/godl/godl"

	// Variant — вариант сборки (source / go_binary).
	Variant = "go_binary"
)

// ReleaseGitHead может быть перезаписан через -ldflags "-X github.com/godl/godl/internal/version.ReleaseGitHead=...".
var ReleaseGitHead = ""

// BuildDate может быть задан при сборке через -ldflags.
var BuildDate = ""

// FullString возвращает полную строку версии (аналог --version в yt-dlp).
func FullString() string {
	if ReleaseGitHead != "" {
		return fmt.Sprintf("godl %s (%s) [%s]", Version, ReleaseGitHead, Channel)
	}
	return fmt.Sprintf("godl %s [%s]", Version, Channel)
}

package builtin

import "github.com/godl/godl/internal/extractor/youtube/pot"

// WebPoPCSP — 1-to-1 аналог WebPoPCSP из yt_dlp/extractor/youtube/pot/_builtin/webpo_cachespec.py.
type WebPoPCSP struct {
	pot.WebPoCacheSpecProvider
}

// IsBuiltin помечает генератор кэш-спецификации как встроенный.
func (WebPoPCSP) IsBuiltin() bool { return true }

// Package builtin — 1-to-1 реализация yt_dlp/extractor/youtube/pot/_builtin/{memory_cache,webpo_cachespec}.py.
package builtin

import (
	"sync"

	"github.com/godl/godl/internal/extractor/youtube/pot"
)

// MemoryLRUPCP — 1-to-1 аналог MemoryLRUPCP из yt_dlp/extractor/youtube/pot/_builtin/memory_cache.py.
type MemoryLRUPCP struct {
	*pot.MemoryCacheProvider
}

var (
	globalCacheOnce sync.Once
	globalCacheInst *MemoryLRUPCP
)

// InitializeGlobalCache инициализирует и возвращает синглтон глобального LRU-кэша PO Token
// (1-to-1 аналог initialize_global_cache из memory_cache.py).
func InitializeGlobalCache(maxSize int) *MemoryLRUPCP {
	globalCacheOnce.Do(func() {
		globalCacheInst = &MemoryLRUPCP{
			MemoryCacheProvider: pot.NewMemoryCacheProvider(maxSize),
		}
	})
	return globalCacheInst
}

// IsBuiltin помечает провайдер как встроенный (BuiltinIEContentProvider).
func (*MemoryLRUPCP) IsBuiltin() bool { return true }

// MemoryLRUPreference возвращает встроенный приоритет 10000 (1-to-1 аналог memorylru_preference).
func MemoryLRUPreference(_ pot.PoTokenCacheProvider, _ pot.PoTokenRequest) int {
	return pot.DefaultMemoryCachePriority
}

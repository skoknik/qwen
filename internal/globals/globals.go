// Package globals — 1-to-1 аналог yt_dlp/globals.py:
// потокобезопасный реестр глобального состояния процесса (Indirect, plugin_dirs, IN_CLI).
package globals

import "sync"

// Indirect — потокобезопасная обёртка над глобальным значением (аналог класса Indirect из yt_dlp/globals.py).
type Indirect[T any] struct {
	mu    sync.RWMutex
	value T
}

// NewIndirect создаёт новую обёртку Indirect с начальным значением.
func NewIndirect[T any](initial T) *Indirect[T] {
	return &Indirect[T]{value: initial}
}

// Get возвращает текущее значение.
func (i *Indirect[T]) Get() T {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return i.value
}

// Set обновляет хранимое значение.
func (i *Indirect[T]) Set(v T) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.value = v
}

var (
	// InCLI указывает, запущен ли godl из CLI (аналог IN_CLI).
	InCLI = NewIndirect(false)

	// AllExtractorsLoaded указывает, загружены ли все экстракторы.
	AllExtractorsLoaded = NewIndirect(false)

	// PluginDirs хранит каталоги поиска плагинов.
	PluginDirs = NewIndirect([]string{"default"})

	// PostprocessorPluginClasses хранит имена подключённых плагинов постобработки.
	PostprocessorPluginClasses = NewIndirect([]string{})
)

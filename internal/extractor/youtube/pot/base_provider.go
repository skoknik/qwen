// 1-to-1 реализация yt_dlp/extractor/youtube/pot/_provider.py:
// IEContentProviderLogger, IEContentProviderError, IEContentProvider,
// BuiltinIEContentProvider, ConfigurationArg, RegisterProviderGeneric, RegisterPreferenceGeneric.
package pot

import (
	"fmt"
	"strings"
)

// IEContentProviderLogger — интерфейс логгера контент-провайдера (info/debug/trace/warning/error).
type IEContentProviderLogger interface {
	Trace(msg string)
	Debug(msg string)
	Info(msg string)
	Warning(msg string)
	Error(msg string)
}

// IEContentProviderError — базовая ошибка провайдера контента YouTube.
type IEContentProviderError struct {
	Message  string
	Expected bool
	Cause    error
}

func (e *IEContentProviderError) Error() string {
	if e == nil {
		return ""
	}
	if e.Cause != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Cause)
	}
	return e.Message
}

func (e *IEContentProviderError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

// IEContentProvider — общий интерфейс для всех провайдеров контента YouTube (POT, Cache, CacheSpec, JSC).
type IEContentProvider interface {
	Name() string
	Version() string
	IsAvailable() bool
}

// BuiltinIEContentProvider помечает встроенный провайдер (в отличие от стороннего плагина).
type BuiltinIEContentProvider interface {
	IEContentProvider
	IsBuiltin() bool
}

// ConfigurationArg извлекает значения аргумента из --extractor-args "<prefix><providerKey>:<argKey>=...".
func ConfigurationArg(args map[string]map[string][]string, prefix, providerKey, argKey string, defaultVal []string) []string {
	if args == nil {
		return defaultVal
	}
	fullKey := strings.ToLower(prefix + strings.TrimSpace(providerKey))
	if m, ok := args[fullKey]; ok {
		if vals, ok2 := m[strings.ToLower(strings.TrimSpace(argKey))]; ok2 && len(vals) > 0 {
			return vals
		}
	}
	return defaultVal
}

// RegisterProviderGeneric добавляет провайдер T в срез реестра с заменой по ключу keyFn.
func RegisterProviderGeneric[T any](list *[]T, item T, keyFn func(T) string) {
	if list == nil {
		return
	}
	k := keyFn(item)
	for i, existing := range *list {
		if keyFn(existing) == k {
			(*list)[i] = item
			return
		}
	}
	*list = append(*list, item)
}

// RegisterPreferenceGeneric добавляет функцию приоритета F в словарь реестра по ключу name.
func RegisterPreferenceGeneric[F any](prefs map[string][]F, name string, fn F) {
	if prefs == nil || name == "" {
		return
	}
	prefs[name] = append(prefs[name], fn)
}

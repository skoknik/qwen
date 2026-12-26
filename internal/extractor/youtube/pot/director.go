// 1-to-1 реализация yt_dlp/extractor/youtube/pot/_director.py:
// ExtractorArgPrefix, YoutubeIEContentProviderLogger, PoTokenCache,
// PoTokenRequestDirector, InitializePotDirector, ProviderDisplayList,
// CleanPoT, ValidateResponse, ValidateCacheSpec.
package pot

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
)

// ExtractorArgPrefix — префикс --extractor-args для PO Token провайдеров.
const ExtractorArgPrefix = "youtubepot-"

// YoutubeIEContentProviderLogger — стандартная реализация IEContentProviderLogger.
type YoutubeIEContentProviderLogger struct {
	Prefix    string
	LogLevel  int // 0=info, 1=debug, 2=trace
	Sink      func(level, msg string)
}

func (l *YoutubeIEContentProviderLogger) emit(level string, minLvl int, msg string) {
	if l == nil || l.Sink == nil || l.LogLevel < minLvl {
		return
	}
	if l.Prefix != "" {
		l.Sink(level, "["+l.Prefix+"] "+msg)
	} else {
		l.Sink(level, msg)
	}
}

func (l *YoutubeIEContentProviderLogger) Trace(msg string)   { l.emit("trace", 2, msg) }
func (l *YoutubeIEContentProviderLogger) Debug(msg string)   { l.emit("debug", 1, msg) }
func (l *YoutubeIEContentProviderLogger) Info(msg string)    { l.emit("info", 0, msg) }
func (l *YoutubeIEContentProviderLogger) Warning(msg string) { l.emit("warning", 0, msg) }
func (l *YoutubeIEContentProviderLogger) Error(msg string)   { l.emit("error", 0, msg) }

// PoTokenCache — фасад над кэшем менеджера (1-to-1 аналог PoTokenCache из _director.py).
type PoTokenCache struct {
	Manager *Manager
}

// Get ищет кэшированный PO Token по запросу req.
func (c *PoTokenCache) Get(req PoTokenRequest) (string, bool) {
	if c == nil || c.Manager == nil {
		return "", false
	}
	spec := c.Manager.findCacheSpec(req)
	if spec == nil {
		return "", false
	}
	key := spec.BuildCacheKey()
	for _, cp := range c.Manager.orderedCaches(req) {
		if tok, ok := cp.Get(key); ok && tok != "" {
			return tok, true
		}
	}
	return "", false
}

// PoTokenRequestDirector — 1-to-1 аналог PoTokenRequestDirector из pot/_director.py.
type PoTokenRequestDirector struct {
	Manager *Manager
	Cache   *PoTokenCache
	Logger  IEContentProviderLogger
}

// InitializePotDirector создаёт директор на базе DefaultManager (аналог initialize_pot_director).
func InitializePotDirector(logger IEContentProviderLogger) *PoTokenRequestDirector {
	return &PoTokenRequestDirector{
		Manager: DefaultManager,
		Cache:   &PoTokenCache{Manager: DefaultManager},
		Logger:  logger,
	}
}

// GetPoToken получает и валидирует PO Token для запроса req.
func (d *PoTokenRequestDirector) GetPoToken(ctx context.Context, req PoTokenRequest) (string, error) {
	mgr := d.Manager
	if mgr == nil {
		mgr = DefaultManager
	}
	resp, err := mgr.FetchPoT(ctx, req)
	if err != nil {
		return "", err
	}
	if err := ValidateResponse(resp); err != nil {
		return "", err
	}
	return CleanPoT(resp.PoToken)
}

// ProviderDisplayList форматирует список провайдеров в стиле "name-version" (аналог provider_display_list).
func ProviderDisplayList(providers []PoTokenProvider) string {
	if len(providers) == 0 {
		return "none"
	}
	names := make([]string, 0, len(providers))
	for _, p := range providers {
		names = append(names, fmt.Sprintf("%s-%s", p.Name(), p.Version()))
	}
	return strings.Join(names, ", ")
}

// CleanPoT нормализует PO Token в base64url (аналог clean_pot из pot/_director.py).
func CleanPoT(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", errors.New("pot: пустой PO token")
	}
	// Преобразуем стандартный base64 (+/) в base64url (-_)
	s = strings.ReplaceAll(s, "+", "-")
	s = strings.ReplaceAll(s, "/", "_")
	// Проверяем корректность base64url декодирования
	if _, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(s, "=")); err != nil {
		return "", fmt.Errorf("pot: некорректный base64url PO token: %w", err)
	}
	return s, nil
}

// ValidateResponse проверяет корректность PoTokenResponse (аналог validate_response).
func ValidateResponse(resp *PoTokenResponse) error {
	if resp == nil {
		return &PoTokenProviderError{Message: "nil PoTokenResponse", Expected: false}
	}
	if _, err := CleanPoT(resp.PoToken); err != nil {
		return &PoTokenProviderError{Message: err.Error(), Expected: false, Cause: err}
	}
	return nil
}

// ValidateCacheSpec проверяет корректность PoTokenCacheSpec (аналог validate_cache_spec).
func ValidateCacheSpec(spec *PoTokenCacheSpec) error {
	if spec == nil {
		return errors.New("pot: nil PoTokenCacheSpec")
	}
	if len(spec.KeyBindings) == 0 {
		return errors.New("pot: PoTokenCacheSpec.KeyBindings пуст")
	}
	if spec.DefaultTTL < 0 {
		return errors.New("pot: отрицательный DefaultTTL")
	}
	return nil
}

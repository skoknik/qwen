// 1-to-1 реализация yt_dlp/extractor/youtube/pot/_registry.py и точные алиасы
// публичных типов из pot/{provider,cache,utils}.py.
package pot

import "fmt"

// Точные алиасы публичных типов апстрима yt-dlp.
type (
	PoTokenContext                 = Context
	PoTokenRequest                 = Request
	PoTokenResponse                = Response
	PoTokenProviderRejectedRequest = RejectedRequestError
	PoTokenProviderError           = ProviderError
	PoTokenProvider                = Provider
	PoTokenCacheProvider           = CacheProvider
	CacheProviderWritePolicy       = CacheWritePolicy
	PoTokenCacheSpec               = CacheSpec
	PoTokenCacheSpecProvider       = CacheSpecProvider
)

// ContentBindingType — 1-to-1 аналог enum ContentBindingType из yt_dlp/extractor/youtube/pot/utils.py.
type ContentBindingType string

const (
	ContentBindingVisitorData ContentBindingType = "visitor_data"
	ContentBindingDataSyncID  ContentBindingType = "datasync_id"
	ContentBindingVideoID     ContentBindingType = "video_id"
)

// PoTokenCacheProviderError — ошибка провайдера кэша PO Token.
type PoTokenCacheProviderError struct {
	Message  string
	Expected bool
	Cause    error
}

func (e *PoTokenCacheProviderError) Error() string {
	if e == nil {
		return ""
	}
	if e.Cause != nil {
		return fmt.Sprintf("pot cache provider error: %s: %v", e.Message, e.Cause)
	}
	return fmt.Sprintf("pot cache provider error: %s", e.Message)
}

func (e *PoTokenCacheProviderError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

// WEBPO_CLIENTS — точное имя константы-списка из yt_dlp/extractor/youtube/pot/utils.py.
var WEBPO_CLIENTS = WebPOClients

// RegisterSpec — 1-to-1 алиас register_spec из pot/cache.py.
func RegisterSpec(sp PoTokenCacheSpecProvider) {
	RegisterCacheSpec(sp)
}

// ProviderBugReportMessage формирует сообщение с ссылкой для баг-репорта провайдера
// (1-to-1 аналог provider_bug_report_message из pot/provider.py).
func ProviderBugReportMessage(p PoTokenProvider) string {
	if p == nil || p.BugReportLocation() == "" {
		return ""
	}
	return fmt.Sprintf("please report this issue to %s (provider: %s %s)", p.BugReportLocation(), p.Name(), p.Version())
}

// Глобальные ссылки реестра (1-to-1 с _registry.py).
var (
	PotProviders                = DefaultManager
	PotPreferences              = DefaultManager
	PotCacheProviders           = DefaultManager
	PotCacheProviderPreferences = DefaultManager
	PotCacheSpecs               = DefaultManager
)

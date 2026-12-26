// 1-to-1 реализация yt_dlp/extractor/youtube/jsc/_registry.py и алиасы имён классов
// из yt_dlp/extractor/youtube/jsc/provider.py.
package jsc

// Точные алиасы публичных типов из yt_dlp/extractor/youtube/jsc/provider.py.
type (
	JsChallengeType                    = ChallengeType
	JsChallengeRequest                 = ChallengeRequest
	NChallengeInput                    = ChallengeInput
	SigChallengeInput                  = ChallengeInput
	JsChallengeProviderResponse        = ProviderResponse
	JsChallengeResponse                = ChallengeResponse
	JsChallengeProviderRejectedRequest = RejectedRequestError
	JsChallengeProviderError           = ProviderError
	JsChallengeProvider                = Provider
)

// JscProviders и JscPreferences — 1-to-1 соответствие _jsc_providers и _jsc_preferences
// из yt_dlp/extractor/youtube/jsc/_registry.py.
var (
	JscProviders   = DefaultRegistry
	JscPreferences = DefaultRegistry
)

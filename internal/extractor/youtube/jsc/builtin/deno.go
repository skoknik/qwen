package builtin

import (
	"github.com/godl/godl/internal/extractor/youtube/jsc"
	"github.com/godl/godl/internal/extractor/youtube/jsc/builtin/vendor"
)

// DenoJCP — 1-to-1 аналог DenoJCP из yt_dlp/extractor/youtube/jsc/_builtin/deno.py.
type DenoJCP struct {
	EJSBaseJCP
}

// NewDenoJCP создаёт встроенный провайдер DenoJCP (приоритет по умолчанию выше остальных внешних рантаймов).
func NewDenoJCP(cfg jsc.ConfigArgs, fetcher jsc.PlayerFetcher) *DenoJCP {
	return &DenoJCP{
		EJSBaseJCP: EJSBaseJCP{
			ExternalProvider: jsc.ExternalProvider{
				ProviderName: "deno",
				ProviderVer:  vendor.VERSION,
				DefaultBin:   "deno",
				Config:       cfg,
				FetchPlayer:  fetcher,
			},
			RuntimeName: "deno",
			MinVersion:  "2.0.0",
			LibVariant:  ScriptVariantDeno,
		},
	}
}

// DenoPreference — 1-to-1 аналог preference() из deno.py.
func DenoPreference(_ jsc.Provider, _ []jsc.ChallengeRequest) int { return 80 }

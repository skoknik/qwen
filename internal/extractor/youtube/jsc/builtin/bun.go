package builtin

import (
	"github.com/godl/godl/internal/extractor/youtube/jsc"
	"github.com/godl/godl/internal/extractor/youtube/jsc/builtin/vendor"
)

// BunJCP — 1-to-1 аналог BunJCP из yt_dlp/extractor/youtube/jsc/_builtin/bun.py.
type BunJCP struct {
	EJSBaseJCP
}

// NewBunJCP создаёт встроенный провайдер BunJCP.
func NewBunJCP(cfg jsc.ConfigArgs, fetcher jsc.PlayerFetcher) *BunJCP {
	return &BunJCP{
		EJSBaseJCP: EJSBaseJCP{
			ExternalProvider: jsc.ExternalProvider{
				ProviderName: "bun",
				ProviderVer:  vendor.VERSION,
				DefaultBin:   "bun",
				Config:       cfg,
				FetchPlayer:  fetcher,
			},
			RuntimeName: "bun",
			MinVersion:  "1.0.31",
			LibVariant:  ScriptVariantBun,
		},
	}
}

// BunPreference — 1-to-1 аналог preference() из bun.py.
func BunPreference(_ jsc.Provider, _ []jsc.ChallengeRequest) int { return 60 }

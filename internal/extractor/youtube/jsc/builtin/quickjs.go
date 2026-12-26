package builtin

import (
	"github.com/godl/godl/internal/extractor/youtube/jsc"
	"github.com/godl/godl/internal/extractor/youtube/jsc/builtin/vendor"
)

// QuickJSJCP — 1-to-1 аналог QuickJSJCP из yt_dlp/extractor/youtube/jsc/_builtin/quickjs.py.
type QuickJSJCP struct {
	EJSBaseJCP
}

// NewQuickJSJCP создаёт встроенный провайдер QuickJSJCP.
func NewQuickJSJCP(cfg jsc.ConfigArgs, fetcher jsc.PlayerFetcher) *QuickJSJCP {
	return &QuickJSJCP{
		EJSBaseJCP: EJSBaseJCP{
			ExternalProvider: jsc.ExternalProvider{
				ProviderName: "quickjs",
				ProviderVer:  vendor.VERSION,
				DefaultBin:   "qjs",
				Config:       cfg,
				FetchPlayer:  fetcher,
			},
			RuntimeName: "quickjs",
			MinVersion:  "2023-12-09",
			LibVariant:  ScriptVariantMinified,
		},
	}
}

// QuickJSPreference — 1-to-1 аналог preference() из quickjs.py.
func QuickJSPreference(_ jsc.Provider, _ []jsc.ChallengeRequest) int { return 20 }

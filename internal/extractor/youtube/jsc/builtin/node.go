package builtin

import (
	"github.com/godl/godl/internal/extractor/youtube/jsc"
	"github.com/godl/godl/internal/extractor/youtube/jsc/builtin/vendor"
)

// NodeJCP — 1-to-1 аналог NodeJCP из yt_dlp/extractor/youtube/jsc/_builtin/node.py.
type NodeJCP struct {
	EJSBaseJCP
}

// NewNodeJCP создаёт встроенный провайдер NodeJCP.
func NewNodeJCP(cfg jsc.ConfigArgs, fetcher jsc.PlayerFetcher) *NodeJCP {
	return &NodeJCP{
		EJSBaseJCP: EJSBaseJCP{
			ExternalProvider: jsc.ExternalProvider{
				ProviderName: "node",
				ProviderVer:  vendor.VERSION,
				DefaultBin:   "node",
				Config:       cfg,
				FetchPlayer:  fetcher,
			},
			RuntimeName: "node",
			MinVersion:  "20.0.0",
			LibVariant:  ScriptVariantMinified,
		},
	}
}

// NodePreference — 1-to-1 аналог preference() из node.py.
func NodePreference(_ jsc.Provider, _ []jsc.ChallengeRequest) int { return 40 }

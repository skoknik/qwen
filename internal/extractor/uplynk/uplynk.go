// Package uplynk — экстрактор Uplynk / Verizon Media (1-to-1 аналог yt_dlp/extractor/uplynk.py).
package uplynk

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "uplynk" }

func (e *Extractor) Domains() []string {
	return []string{"uplynk.com", "content.uplynk.com", "content-ausc1.uplynk.com"}
}

var reUplynkID = regexp.MustCompile(`/(?:preplay/)?(?:ext/[0-9a-f]{32}/)?([0-9a-f]{32})\.(?:m3u8|json)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reUplynkID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reUplynkID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Uplynk из %s", u)
	}
	id := m[1]
	infoURL := "https://content.uplynk.com/player/assetinfo/" + id + ".json"
	raw, err := opts.Client.GetContext(ctx, infoURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Uplynk assetinfo API: %w", err)
	}
	return ParseAssetInfoJSON(raw, id, u.String())
}

type uplynkAsset struct {
	Asset    string  `json:"asset"`
	Desc     string  `json:"desc"`
	Duration float64 `json:"duration"`
	Thumb    string  `json:"default_poster_url"`
	Owner    string  `json:"owner"`
}

// ParseAssetInfoJSON разбирает assetinfo JSON Uplynk.
func ParseAssetInfoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var a uplynkAsset
	if err := json.Unmarshal(data, &a); err != nil {
		return nil, fmt.Errorf("разбор JSON Uplynk: %w", err)
	}
	id := a.Asset
	if id == "" {
		id = fallbackID
	}
	title := a.Desc
	if title == "" {
		title = id
	}
	hlsURL := "https://content.uplynk.com/" + id + ".m3u8"
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Duration:   a.Duration,
		Thumbnail:  a.Thumb,
		Uploader:   a.Owner,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "uplynk",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      hlsURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

// Package niconicochannelplus — экстрактор Niconico Channel+ (Япония) nicochannel.jp (1-to-1 аналог yt_dlp/extractor/niconicochannelplus.py).
package niconicochannelplus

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

func (e *Extractor) Name() string { return "niconicochannelplus" }

func (e *Extractor) Domains() []string {
	return []string{"nicochannel.jp", "www.nicochannel.jp"}
}

var reNicoChPath = regexp.MustCompile(`/[^/]+/(?:video|live)/([A-Za-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNicoChPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "nicochannel"
	if m := reNicoChPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://nfc-api.nicochannel.jp/fc/video_pages/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("NiconicoChannelPlus: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type ncpVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hlsUrl"`
}

// ParseVideoJSON разбирает JSON-метаданные Niconico Channel+.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v ncpVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON NiconicoChannelPlus: %w", err)
	}
	if v.HLSURL == "" {
		return nil, fmt.Errorf("потоки NiconicoChannelPlus %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "Niconico Channel+ " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "niconicochannelplus",
		Formats: []model.Format{
			{
				ID:       "ncp-hls",
				URL:      v.HLSURL,
				Ext:      "m3u8",
				Protocol: "m3u8_native",
				HasVideo: true,
				HasAudio: true,
				Quality:  11080,
			},
		},
	}, nil
}

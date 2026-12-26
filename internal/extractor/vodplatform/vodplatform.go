// Package vodplatform — экстрактор VOD Platform vod-platform.net (1-to-1 аналог yt_dlp/extractor/vodplatform.py).
package vodplatform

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

func (e *Extractor) Name() string { return "vodplatform" }

func (e *Extractor) Domains() []string {
	return []string{"vod-platform.net", "embed.vod-platform.net"}
}

var reVODPlatformID = regexp.MustCompile(`/Embed/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reVODPlatformID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "vodplatform"
	if m := reVODPlatformID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://embed.vod-platform.net/api/embed/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("VODPlatform: %w", err)
	}
	return ParseEmbedJSON(raw, id, u.String())
}

type vodEmbed struct {
	Title     string  `json:"title"`
	Duration  float64 `json:"duration"`
	Poster    string  `json:"poster"`
	StreamURL string  `json:"stream_url"`
	IsLive    bool    `json:"is_live"`
}

// ParseEmbedJSON разбирает JSON-поток VOD Platform.
func ParseEmbedJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v vodEmbed
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON VODPlatform: %w", err)
	}
	if v.StreamURL == "" {
		return nil, fmt.Errorf("поток VODPlatform %s не найден", id)
	}
	title := v.Title
	if title == "" {
		title = "VODPlatform " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Duration:   v.Duration,
		Thumbnail:  v.Poster,
		IsLive:     v.IsLive,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "vodplatform",
		Formats: []model.Format{{
			ID:       "vodplatform-hls",
			URL:      v.StreamURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

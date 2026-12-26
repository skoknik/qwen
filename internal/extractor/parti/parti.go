// Package parti — экстрактор Parti parti.com (1-to-1 аналог yt_dlp/extractor/parti.py).
package parti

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

func (e *Extractor) Name() string { return "parti" }

func (e *Extractor) Domains() []string {
	return []string{"parti.com", "www.parti.com"}
}

var rePartiID = regexp.MustCompile(`/(?:creator|video)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePartiID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "parti"
	if m := rePartiID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://api-backend.parti.com/parti_v2/profile/get_livestream_channel_info/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Parti: %w", err)
	}
	return ParseChannelJSON(raw, id, u.String())
}

type partiChannel struct {
	ChannelInfo struct {
		Title      string `json:"event_name"`
		Creator    string `json:"user_name"`
		PlaybackID string `json:"playback_url"`
		IsLive     bool   `json:"is_streaming_live_now"`
	} `json:"channel_info"`
}

// ParseChannelJSON разбирает JSON-трансляцию Parti.
func ParseChannelJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var c partiChannel
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		return nil, fmt.Errorf("разбор JSON Parti: %w", err)
	}
	if c.ChannelInfo.PlaybackID == "" {
		return nil, fmt.Errorf("поток Parti %s не найден", id)
	}
	title := c.ChannelInfo.Title
	if title == "" {
		title = "Parti " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   c.ChannelInfo.Creator,
		IsLive:     c.ChannelInfo.IsLive,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "parti",
		Formats: []model.Format{{
			ID:       "parti-hls",
			URL:      c.ChannelInfo.PlaybackID,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

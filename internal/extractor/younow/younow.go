// Package younow — экстрактор YouNow younow.com (1-to-1 аналог yt_dlp/extractor/younow.py).
package younow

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

func (e *Extractor) Name() string { return "younow" }

func (e *Extractor) Domains() []string {
	return []string{"younow.com", "www.younow.com"}
}

var reYouNowPath = regexp.MustCompile(`^/([^/?#]+)(?:/(\d+))?`)

func (e *Extractor) Accept(u *url.URL) bool {
	m := reYouNowPath.FindStringSubmatch(u.Path)
	if m == nil {
		return false
	}
	switch m[1] {
	case "", "explore", "about", "terms", "privacy":
		return false
	}
	return true
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "younow"
	if m := reYouNowPath.FindStringSubmatch(u.Path); m != nil {
		if m[2] != "" {
			id = m[2]
		} else {
			id = m[1]
		}
	}
	apiURL := fmt.Sprintf("https://api.younow.com/php/api/broadcast/info/curId=0/user=%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("YouNow: %w", err)
	}
	return ParseBroadcastJSON(raw, id, u.String())
}

type youNowBroadcast struct {
	BroadcastID string `json:"broadcastId"`
	Title       string `json:"title"`
	Username    string `json:"username"`
	HLS         string `json:"hls"`
	IsLive      bool   `json:"is_live"`
}

// ParseBroadcastJSON разбирает JSON-метаданные трансляции YouNow.
func ParseBroadcastJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var b youNowBroadcast
	if err := json.Unmarshal([]byte(raw), &b); err != nil {
		return nil, fmt.Errorf("разбор JSON YouNow: %w", err)
	}
	if b.HLS == "" {
		return nil, fmt.Errorf("поток YouNow %s не найден", id)
	}
	vid := b.BroadcastID
	if vid == "" {
		vid = id
	}
	title := b.Title
	if title == "" {
		title = "YouNow " + vid
	}
	return &model.VideoInfo{
		ID:         vid,
		Title:      title,
		Uploader:   b.Username,
		IsLive:     b.IsLive,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "younow",
		Formats: []model.Format{{
			ID:       "younow-hls",
			URL:      b.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

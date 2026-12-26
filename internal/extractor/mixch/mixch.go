// Package mixch — экстрактор MixChannel / ミクチャ (Япония) mixch.tv (1-to-1 аналог yt_dlp/extractor/mixch.py).
package mixch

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

func (e *Extractor) Name() string { return "mixch" }

func (e *Extractor) Domains() []string {
	return []string{"mixch.tv", "www.mixch.tv"}
}

var reMixchPath = regexp.MustCompile(`/(?:u|archive)/(\d+)(?:/live)?`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMixchPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "mixch"
	if m := reMixchPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://mixch.tv/api-web/users/%s/live", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Mixch: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type mixchLive struct {
	Title    string  `json:"title"`
	UserName string  `json:"userName"`
	Duration float64 `json:"duration"`
	HLS      string  `json:"hls"`
	IsLive   bool    `json:"isLive"`
}

// ParseVideoJSON разбирает JSON-поток Mixch.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v mixchLive
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Mixch: %w", err)
	}
	if v.HLS == "" {
		return nil, fmt.Errorf("потоки Mixch %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "Mixch " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   v.UserName,
		Duration:   v.Duration,
		IsLive:     v.IsLive,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "mixch",
		Formats: []model.Format{
			{
				ID:       "mixch-hls",
				URL:      v.HLS,
				Ext:      "m3u8",
				Protocol: "m3u8_native",
				HasVideo: true,
				HasAudio: true,
				Quality:  11080,
			},
		},
	}, nil
}

// Package vidflex — экстрактор Vidflex vidflex.com (1-to-1 аналог yt_dlp/extractor/vidflex.py).
package vidflex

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

func (e *Extractor) Name() string { return "vidflex" }

func (e *Extractor) Domains() []string {
	return []string{"vidflex.com", "vidflex.tv"}
}

var reVidflexID = regexp.MustCompile(`/v/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reVidflexID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "vidflex"
	if m := reVidflexID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://api.vidflex.com/v1/videos/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Vidflex: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type vidflexVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hls_url"`
	IsLive      bool    `json:"is_live"`
}

// ParseVideoJSON разбирает JSON-видео Vidflex.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v vidflexVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Vidflex: %w", err)
	}
	if v.HLSURL == "" {
		return nil, fmt.Errorf("поток Vidflex %s не найден", id)
	}
	title := v.Title
	if title == "" {
		title = "Vidflex " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		IsLive:      v.IsLive,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "vidflex",
		Formats: []model.Format{{
			ID:       "vidflex-hls",
			URL:      v.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

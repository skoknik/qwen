// Package pokergo — экстрактор PokerGO pokergo.com (1-to-1 аналог yt_dlp/extractor/pokergo.py).
package pokergo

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

func (e *Extractor) Name() string { return "pokergo" }

func (e *Extractor) Domains() []string {
	return []string{"pokergo.com", "www.pokergo.com"}
}

var rePokerGoPath = regexp.MustCompile(`/videos/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePokerGoPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "pokergo"
	if m := rePokerGoPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://api.pokergo.com/v4/web/videos/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("PokerGO: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type pokergoVideo struct {
	Data struct {
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"duration"`
		Thumbnail   string  `json:"thumbnail"`
		HLSURL      string  `json:"hls_url"`
	} `json:"data"`
}

// ParseVideoJSON разбирает JSON-метаданные турнира PokerGO.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v pokergoVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON PokerGO: %w", err)
	}
	if v.Data.HLSURL == "" {
		return nil, fmt.Errorf("HLS-поток PokerGO %s не найден", id)
	}
	title := v.Data.Title
	if title == "" {
		title = "PokerGO " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Data.Description,
		Duration:    v.Data.Duration,
		Thumbnail:   v.Data.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "pokergo",
		Formats: []model.Format{{
			ID:       "pokergo-hls",
			URL:      v.Data.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

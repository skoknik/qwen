// Package tarangplus — экстрактор TarangPlus tarangplus.in (1-to-1 аналог yt_dlp/extractor/tarangplus.py).
package tarangplus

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

func (e *Extractor) Name() string { return "tarangplus" }

func (e *Extractor) Domains() []string {
	return []string{"tarangplus.in", "www.tarangplus.in"}
}

var reTarangID = regexp.MustCompile(`/(?:movies|shows|live-tv)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTarangID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "tarangplus"
	if m := reTarangID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.tarangplus.in/api/v1/content/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("TarangPlus: %w", err)
	}
	return ParseContentJSON(raw, id, u.String())
}

type tarangContent struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	HLSURL      string  `json:"hls_url"`
	IsLive      bool    `json:"is_live"`
}

// ParseContentJSON разбирает JSON-контент TarangPlus.
func ParseContentJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var c tarangContent
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		return nil, fmt.Errorf("разбор JSON TarangPlus: %w", err)
	}
	if c.HLSURL == "" {
		return nil, fmt.Errorf("поток TarangPlus %s не найден", id)
	}
	title := c.Title
	if title == "" {
		title = "TarangPlus " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: c.Description,
		Duration:    c.Duration,
		Thumbnail:   c.Poster,
		IsLive:      c.IsLive,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "tarangplus",
		Formats: []model.Format{{
			ID:       "tarangplus-hls",
			URL:      c.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

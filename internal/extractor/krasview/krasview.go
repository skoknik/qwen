// Package krasview — экстрактор Krasview.ru (1-to-1 аналог yt_dlp/extractor/krasview.py).
package krasview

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

func (e *Extractor) Name() string { return "krasview" }

func (e *Extractor) Domains() []string {
	return []string{"krasview.ru", "www.krasview.ru"}
}

var reKVID = regexp.MustCompile(`/(?:video|embed)/(\d+)`)
var reKVFlash = regexp.MustCompile(`video_hash\s*=\s*['"]([^'"]+)['"]`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reKVID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reKVID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Krasview из %s", u)
	}
	id := m[1]
	apiURL := "https://krasview.ru/api/video/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Krasview API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type kvResp struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumb       string  `json:"thumb"`
	URL         string  `json:"url"`
}

// ParseVideoJSON разбирает JSON видео Krasview.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var resp kvResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Krasview: %w", err)
	}
	if resp.URL == "" {
		return nil, fmt.Errorf("поток Krasview %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.Description,
		Duration:    resp.Duration,
		Thumbnail:   resp.Thumb,
		Uploader:    "Krasview",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "krasview",
		Formats: []model.Format{{
			ID:       "mp4",
			URL:      resp.URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}

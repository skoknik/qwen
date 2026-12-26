// Package gaia — экстрактор Gaia gaia.com (1-to-1 аналог yt_dlp/extractor/gaia.py).
package gaia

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

func (e *Extractor) Name() string { return "gaia" }

func (e *Extractor) Domains() []string {
	return []string{"gaia.com", "www.gaia.com"}
}

var reGaiaPath = regexp.MustCompile(`/video/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reGaiaPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "gaia"
	if m := reGaiaPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://brooklyn.gaia.com/v2/videos/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Gaia: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type gaiaVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	HeroImage   string  `json:"heroImage"`
	MediaURLs   struct {
		HLS string `json:"bcHLS"`
	} `json:"mediaUrls"`
}

// ParseVideoJSON разбирает JSON-метаданные видео Gaia.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v gaiaVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Gaia: %w", err)
	}
	if v.MediaURLs.HLS == "" {
		return nil, fmt.Errorf("HLS-поток Gaia %s не найден", id)
	}
	title := v.Title
	if title == "" {
		title = "Gaia " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.HeroImage,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "gaia",
		Formats: []model.Format{{
			ID:       "gaia-hls",
			URL:      v.MediaURLs.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

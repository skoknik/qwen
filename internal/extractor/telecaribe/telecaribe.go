// Package telecaribe — экстрактор Telecaribe (Колумбия) telecaribe.co (1-to-1 аналог yt_dlp/extractor/telecaribe.py).
package telecaribe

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

func (e *Extractor) Name() string { return "telecaribe" }

func (e *Extractor) Domains() []string {
	return []string{"telecaribe.co", "www.telecaribe.co", "play.telecaribe.co"}
}

var reTCPath = regexp.MustCompile(`/(?:video|programa|capitulo|en-vivo)/([a-z0-9-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTCPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "telecaribe"
	if m := reTCPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://play.telecaribe.co/api/v1/media/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Telecaribe: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type tcVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	HLS         string  `json:"hls"`
}

// ParseVideoJSON разбирает JSON-метаданные Telecaribe.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v tcVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Telecaribe: %w", err)
	}
	if v.HLS == "" {
		return nil, fmt.Errorf("потоки Telecaribe %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "Telecaribe " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "telecaribe",
		Formats: []model.Format{
			{
				ID:       "tc-hls",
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

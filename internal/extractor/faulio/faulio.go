// Package faulio — экстрактор Faulio OTT (ближневосточные и международные каналы) (1-to-1 аналог yt_dlp/extractor/faulio.py).
package faulio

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

func (e *Extractor) Name() string { return "faulio" }

func (e *Extractor) Domains() []string {
	return []string{"faulio.com", "player.faulio.com"}
}

var reFaulioPath = regexp.MustCompile(`/(?:video|live)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reFaulioPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "faulio"
	if m := reFaulioPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://player.faulio.com/api/v1/video/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Faulio: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type faulioVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Image       string  `json:"image"`
	Blocks      struct {
		HLS string `json:"hls"`
	} `json:"blocks"`
}

// ParseVideoJSON разбирает JSON-метаданные видеоплатформы Faulio.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v faulioVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Faulio: %w", err)
	}
	if v.Blocks.HLS == "" {
		return nil, fmt.Errorf("HLS-поток Faulio %s не найден", id)
	}
	title := v.Title
	if title == "" {
		title = "Faulio " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Image,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "faulio",
		Formats: []model.Format{{
			ID:       "faulio-hls",
			URL:      v.Blocks.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

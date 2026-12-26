// Package glomex — экстрактор Glomex (европейская видеосеть медиаиздателей) player.glomex.com (1-to-1 аналог yt_dlp/extractor/glomex.py).
package glomex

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

func (e *Extractor) Name() string { return "glomex" }

func (e *Extractor) Domains() []string {
	return []string{"player.glomex.com", "glomex.com", "exchange.glomex.com"}
}

var reGlomexID = regexp.MustCompile(`v-[a-z0-9]+`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reGlomexID.MatchString(u.String())
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "glomex"
	if m := reGlomexID.FindString(u.String()); m != "" {
		id = m
	}
	apiURL := fmt.Sprintf("https://integration-cloudfront-eu-west-1.mes.glomex.cloud/content/%s.json", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Glomex: %w", err)
	}
	return ParseContentJSON(raw, id, u.String())
}

type glomexContent struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Image       string  `json:"image"`
	Source      struct {
		HLS string `json:"hls"`
		MP4 string `json:"mp4"`
	} `json:"source"`
}

// ParseContentJSON разбирает JSON-метаданные ролика Glomex.
func ParseContentJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var c glomexContent
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		return nil, fmt.Errorf("разбор JSON Glomex: %w", err)
	}
	var formats []model.Format
	if c.Source.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "glomex-hls",
			URL:      c.Source.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if c.Source.MP4 != "" {
		formats = append(formats, model.Format{
			ID:       "glomex-mp4",
			URL:      c.Source.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Glomex %s не найдены", id)
	}
	title := c.Title
	if title == "" {
		title = "Glomex " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: c.Description,
		Duration:    c.Duration,
		Thumbnail:   c.Image,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "glomex",
		Formats:     formats,
	}, nil
}

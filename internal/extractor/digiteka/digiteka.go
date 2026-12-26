// Package digiteka — экстрактор Digiteka (Ultimedia, Франция) ultimedia.com (1-to-1 аналог yt_dlp/extractor/digiteka.py).
package digiteka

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

func (e *Extractor) Name() string { return "digiteka" }

func (e *Extractor) Domains() []string {
	return []string{"ultimedia.com", "www.ultimedia.com", "digiteka.com"}
}

var reDigitekaPath = regexp.MustCompile(`/deliver/generic/iframe/mdtk/\d+/src/([a-zA-Z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDigitekaPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "digiteka"
	if m := reDigitekaPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Digiteka: %w", err)
	}
	return ParseIframeHTML(htmlDoc, id, u.String())
}

var reDKConfig = regexp.MustCompile(`(?s)var\s+ytconfig\s*=\s*(\{.*?\});`)

type dkConfig struct {
	Title    string  `json:"title"`
	Duration float64 `json:"duration"`
	Poster   string  `json:"poster"`
	MP4      string  `json:"mp4"`
	HLS      string  `json:"hls"`
}

// ParseIframeHTML разбирает конфигурацию встроенного плеера Digiteka / Ultimedia.
func ParseIframeHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	m := reDKConfig.FindStringSubmatch(htmlDoc)
	if m == nil {
		return nil, fmt.Errorf("конфигурация Digiteka %s не найдена", id)
	}
	var cfg dkConfig
	if err := json.Unmarshal([]byte(m[1]), &cfg); err != nil {
		return nil, fmt.Errorf("разбор JSON Digiteka: %w", err)
	}
	var formats []model.Format
	if cfg.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "digiteka-hls",
			URL:      cfg.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if cfg.MP4 != "" {
		formats = append(formats, model.Format{
			ID:       "digiteka-mp4",
			URL:      cfg.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Digiteka %s не найдены", id)
	}
	title := cfg.Title
	if title == "" {
		title = "Digiteka " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Duration:   cfg.Duration,
		Thumbnail:  cfg.Poster,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "digiteka",
		Formats:    formats,
	}, nil
}

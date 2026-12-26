// Package mir24tv — экстрактор МИР 24 mir24.tv (1-to-1 аналог yt_dlp/extractor/mir24tv.py).
package mir24tv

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

func (e *Extractor) Name() string { return "mir24tv" }

func (e *Extractor) Domains() []string {
	return []string{"mir24.tv", "www.mir24.tv"}
}

var reMir24ID = regexp.MustCompile(`/(?:video|news)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMir24ID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "mir24"
	if m := reMir24ID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("MIR24: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var reMir24Player = regexp.MustCompile(`player\.setup\((\{.*?\})\)`)

type mir24Config struct {
	Title    string  `json:"title"`
	Image    string  `json:"image"`
	Duration float64 `json:"duration"`
	File     string  `json:"file"`
}

// ParsePageHTML разбирает конфигурацию плеера МИР 24.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	m := reMir24Player.FindStringSubmatch(htmlDoc)
	if m == nil {
		return nil, fmt.Errorf("конфигурация плеера МИР 24 %s не найдена", id)
	}
	var cfg mir24Config
	if err := json.Unmarshal([]byte(m[1]), &cfg); err != nil {
		return nil, fmt.Errorf("разбор JSON МИР 24: %w", err)
	}
	if cfg.File == "" {
		return nil, fmt.Errorf("поток МИР 24 %s не найден", id)
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      cfg.Title,
		Duration:   cfg.Duration,
		Thumbnail:  cfg.Image,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "mir24tv",
		Formats: []model.Format{{
			ID:       "mir24-hls",
			URL:      cfg.File,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}

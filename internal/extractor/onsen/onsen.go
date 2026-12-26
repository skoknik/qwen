// Package onsen — экстрактор Onsen Internet Radio (Япония) onsen.ag (1-to-1 аналог yt_dlp/extractor/onsen.py).
package onsen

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

func (e *Extractor) Name() string { return "onsen" }

func (e *Extractor) Domains() []string {
	return []string{"onsen.ag", "www.onsen.ag"}
}

var reOnsenPath = regexp.MustCompile(`/program/([a-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reOnsenPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "onsen"
	if m := reOnsenPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.onsen.ag/web_api/programs/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Onsen: %w", err)
	}
	return ParseProgramJSON(raw, id, u.String())
}

type onsenProgram struct {
	Title    string `json:"title"`
	Contents []struct {
		ID           string  `json:"id"`
		Title        string  `json:"title"`
		Duration     float64 `json:"duration"`
		StreamingURL string  `json:"streaming_url"`
		Movie        bool    `json:"movie"`
	} `json:"contents"`
}

// ParseProgramJSON разбирает JSON-эпизоды радиостанции Onsen.
func ParseProgramJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var p onsenProgram
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		return nil, fmt.Errorf("разбор JSON Onsen: %w", err)
	}
	var formats []model.Format
	var dur float64
	title := p.Title
	for i, c := range p.Contents {
		if c.StreamingURL == "" {
			continue
		}
		if dur == 0 && c.Duration > 0 {
			dur = c.Duration
		}
		if title == "" {
			title = c.Title
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("onsen-%d", i),
			URL:      c.StreamingURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: c.Movie,
			HasAudio: true,
			Quality:  192,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Onsen %s не найдены", id)
	}
	if title == "" {
		title = "Onsen " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Duration:   dur,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "onsen",
		Formats:    formats,
	}, nil
}

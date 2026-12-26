// Package veo — экстрактор Veo Sports app.veo.co (1-to-1 аналог yt_dlp/extractor/veo.py).
package veo

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "veo" }

func (e *Extractor) Domains() []string {
	return []string{"app.veo.co", "veo.co"}
}

var reVeoMatch = regexp.MustCompile(`/matches/([A-Za-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reVeoMatch.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "veo"
	if m := reVeoMatch.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://app.veo.co/api/app/matches/%s/videos/", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Veo: %w", err)
	}
	return ParseMatchJSON(raw, id, u.String())
}

type veoMatch struct {
	Title    string  `json:"title"`
	Duration float64 `json:"duration"`
	Videos   []struct {
		URL    string `json:"url"`
		Type   string `json:"type"`
		Width  int    `json:"width"`
		Height int    `json:"height"`
	} `json:"videos"`
}

// ParseMatchJSON разбирает JSON-ответ API матча Veo.
func ParseMatchJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var m veoMatch
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, fmt.Errorf("разбор JSON Veo: %w", err)
	}
	var formats []model.Format
	for i, v := range m.Videos {
		if strings.TrimSpace(v.URL) == "" {
			continue
		}
		ext, proto := "mp4", "https"
		if strings.Contains(v.URL, ".m3u8") {
			ext, proto = "m3u8", "m3u8_native"
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("veo-%d", i+1),
			URL:      v.URL,
			Ext:      ext,
			Width:    v.Width,
			Height:   v.Height,
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + v.Height,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Veo %s не найдены", id)
	}
	title := strings.TrimSpace(m.Title)
	if title == "" {
		title = "Veo Match " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Duration:   m.Duration,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "veo",
		Formats:    formats,
	}, nil
}

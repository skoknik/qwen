// Package jixie — экстрактор Jixie Media jixie.media (1-to-1 аналог yt_dlp/extractor/jixie.py).
package jixie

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

func (e *Extractor) Name() string { return "jixie" }

func (e *Extractor) Domains() []string {
	return []string{"jixie.media", "scripts.jixie.media"}
}

var reJixieID = regexp.MustCompile(`/video/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reJixieID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "jixie"
	if m := reJixieID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://scripts.jixie.media/api/v1/videos/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Jixie: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type jixieVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	Streams     []struct {
		URL  string `json:"url"`
		Type string `json:"type"`
	} `json:"streams"`
}

// ParseVideoJSON разбирает JSON-потоки Jixie Media.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v jixieVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Jixie: %w", err)
	}
	var formats []model.Format
	for i, s := range v.Streams {
		if s.URL == "" {
			continue
		}
		ext := "m3u8"
		proto := "m3u8_native"
		if s.Type == "mp4" {
			ext = "mp4"
			proto = "https"
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("jixie-%d", i),
			URL:      s.URL,
			Ext:      ext,
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080 - i*100,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Jixie %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "Jixie " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "jixie",
		Formats:     formats,
	}, nil
}

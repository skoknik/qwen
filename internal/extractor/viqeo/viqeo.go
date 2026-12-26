// Package viqeo — экстрактор Viqeo viqeo.tv (1-to-1 аналог yt_dlp/extractor/viqeo.py).
package viqeo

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

func (e *Extractor) Name() string { return "viqeo" }

func (e *Extractor) Domains() []string {
	return []string{"viqeo.tv", "cdn.viqeo.tv"}
}

var reViqeoID = regexp.MustCompile(`/embed/\?vid=([a-f0-9]+)|/v/([a-f0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reViqeoID.MatchString(u.Path) || u.Query().Get("vid") != ""
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("vid")
	if id == "" {
		id = "viqeo"
		if m := reViqeoID.FindStringSubmatch(u.Path); m != nil && m[2] != "" {
			id = m[2]
		}
	}
	apiURL := fmt.Sprintf("https://cdn.viqeo.tv/embed/?vid=%s&format=json", url.QueryEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Viqeo: %w", err)
	}
	return ParseMediaJSON(raw, id, u.String())
}

type viqeoMedia struct {
	Duration   float64 `json:"duration"`
	MediaFiles []struct {
		URL    string `json:"url"`
		Type   string `json:"type"`
		Height int    `json:"height"`
	} `json:"mediaFiles"`
}

// ParseMediaJSON разбирает JSON-файлы плеера Viqeo.
func ParseMediaJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var m viqeoMedia
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, fmt.Errorf("разбор JSON Viqeo: %w", err)
	}
	var formats []model.Format
	for i, f := range m.MediaFiles {
		if f.URL == "" {
			continue
		}
		ext := "mp4"
		proto := "https"
		if f.Type == "hls" {
			ext = "m3u8"
			proto = "m3u8_native"
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("viqeo-%d", i),
			URL:      f.URL,
			Ext:      ext,
			Protocol: proto,
			Height:   f.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + f.Height,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Viqeo %s не найдены", id)
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      "Viqeo " + id,
		Duration:   m.Duration,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "viqeo",
		Formats:    formats,
	}, nil
}

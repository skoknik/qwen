// Package vbox7 — экстрактор Vbox7 (Болгария) vbox7.com (1-to-1 аналог yt_dlp/extractor/vbox7.py).
package vbox7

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

func (e *Extractor) Name() string { return "vbox7" }

func (e *Extractor) Domains() []string {
	return []string{"vbox7.com", "www.vbox7.com", "i49.vbox7.com"}
}

var reVbox7Path = regexp.MustCompile(`/play:([0-9a-f]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reVbox7Path.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "vbox7"
	if m := reVbox7Path.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.vbox7.com/aj/player/item/options?vid=%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Vbox7: %w", err)
	}
	return ParseOptionsJSON(raw, id, u.String())
}

type vbox7Resp struct {
	Options struct {
		Title    string  `json:"title"`
		Uploader string  `json:"uploader"`
		Duration float64 `json:"duration"`
		Poster   string  `json:"poster"`
		Src      string  `json:"src"`
	} `json:"options"`
}

// ParseOptionsJSON разбирает JSON-ответ Vbox7 player options.
func ParseOptionsJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var resp vbox7Resp
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Vbox7: %w", err)
	}
	if resp.Options.Src == "" {
		return nil, fmt.Errorf("видеопоток Vbox7 %s не найден", id)
	}
	title := resp.Options.Title
	if title == "" {
		title = "Vbox7 " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   resp.Options.Uploader,
		Duration:   resp.Options.Duration,
		Thumbnail:  resp.Options.Poster,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "vbox7",
		Formats: []model.Format{{
			ID:       "vbox7-mp4",
			URL:      resp.Options.Src,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}

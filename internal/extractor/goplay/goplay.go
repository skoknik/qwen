// Package goplay — экстрактор GoPlay (Бельгия, Play4/Play5/Play6) goplay.be (1-to-1 аналог yt_dlp/extractor/goplay.py).
package goplay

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

func (e *Extractor) Name() string { return "goplay" }

func (e *Extractor) Domains() []string {
	return []string{"goplay.be", "www.goplay.be"}
}

var reGoPlayPath = regexp.MustCompile(`/video/([^/]+)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reGoPlayPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "goplay"
	if m := reGoPlayPath.FindStringSubmatch(u.Path); m != nil {
		id = m[2]
	}
	apiURL := fmt.Sprintf("https://api.goplay.be/web/v1/videos/short-form/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("GoPlay: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type goplayVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"posterImage"`
	ManifestURL string  `json:"manifestUrl"`
}

// ParseVideoJSON разбирает JSON-метаданные видео GoPlay.be.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v goplayVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON GoPlay: %w", err)
	}
	if v.ManifestURL == "" {
		return nil, fmt.Errorf("поток GoPlay %s не найден", id)
	}
	title := v.Title
	if title == "" {
		title = "GoPlay " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "goplay",
		Formats: []model.Format{{
			ID:       "goplay-hls",
			URL:      v.ManifestURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

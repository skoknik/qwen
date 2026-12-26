// Package duoplay — экстрактор Duoplay (Эстония) duoplay.ee (1-to-1 аналог yt_dlp/extractor/duoplay.py).
package duoplay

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

func (e *Extractor) Name() string { return "duoplay" }

func (e *Extractor) Domains() []string {
	return []string{"duoplay.ee", "www.duoplay.ee"}
}

var reDuoplayPath = regexp.MustCompile(`/(\d+)/[a-zA-Z0-9_-]+`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDuoplayPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "duoplay"
	if m := reDuoplayPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://duoplay.ee/api/v1/episodes/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Duoplay: %w", err)
	}
	return ParseEpisodeJSON(raw, id, u.String())
}

type duoplayEpisode struct {
	Title       string  `json:"title"`
	Synopsis    string  `json:"synopsis"`
	Duration    float64 `json:"duration"`
	Image       string  `json:"image"`
	ManifestURL string  `json:"manifestUrl"`
}

// ParseEpisodeJSON разбирает JSON-метаданные эпизода Duoplay.
func ParseEpisodeJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var ep duoplayEpisode
	if err := json.Unmarshal([]byte(raw), &ep); err != nil {
		return nil, fmt.Errorf("разбор JSON Duoplay: %w", err)
	}
	if ep.ManifestURL == "" {
		return nil, fmt.Errorf("поток Duoplay %s не найден", id)
	}
	title := ep.Title
	if title == "" {
		title = "Duoplay " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: ep.Synopsis,
		Duration:    ep.Duration,
		Thumbnail:   ep.Image,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "duoplay",
		Formats: []model.Format{{
			ID:       "duoplay-hls",
			URL:      ep.ManifestURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

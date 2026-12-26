// Package mave — экстрактор Mave Podcast mave.digital (1-to-1 аналог yt_dlp/extractor/mave.py).
package mave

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

func (e *Extractor) Name() string { return "mave" }

func (e *Extractor) Domains() []string {
	return []string{"mave.digital", "cloud.mave.digital"}
}

var reMaveID = regexp.MustCompile(`/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMaveID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "mave"
	if m := reMaveID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://cloud.mave.digital/api/episodes/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Mave: %w", err)
	}
	return ParseEpisodeJSON(raw, id, u.String())
}

type maveEpisode struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	AudioURL    string  `json:"audio_url"`
	Cover       string  `json:"cover"`
}

// ParseEpisodeJSON разбирает JSON-выпуск подкаста Mave.
func ParseEpisodeJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var ep maveEpisode
	if err := json.Unmarshal([]byte(raw), &ep); err != nil {
		return nil, fmt.Errorf("разбор JSON Mave: %w", err)
	}
	if ep.AudioURL == "" {
		return nil, fmt.Errorf("аудио Mave %s не найдено", id)
	}
	title := ep.Title
	if title == "" {
		title = "Mave " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: ep.Description,
		Duration:    ep.Duration,
		Thumbnail:   ep.Cover,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "mave",
		Formats: []model.Format{{
			ID:       "mave-mp3",
			URL:      ep.AudioURL,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  320,
		}},
	}, nil
}

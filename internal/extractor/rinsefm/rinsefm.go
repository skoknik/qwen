// Package rinsefm — экстрактор Rinse FM rinse.fm (1-to-1 аналог yt_dlp/extractor/rinsefm.py).
package rinsefm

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

func (e *Extractor) Name() string { return "rinsefm" }

func (e *Extractor) Domains() []string {
	return []string{"rinse.fm", "www.rinse.fm"}
}

var reRinsePath = regexp.MustCompile(`/episodes/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRinsePath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "rinsefm"
	if m := reRinsePath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := "https://api.rinse.fm/episodes/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Rinse FM API: %w", err)
	}
	return ParseEpisodeJSON(raw, id, u.String())
}

type rinseEpisode struct {
	ID       string  `json:"id"`
	Title    string  `json:"title"`
	Duration float64 `json:"duration"`
	Image    string  `json:"featuredImage"`
	FileURL  string  `json:"fileUrl"`
}

// ParseEpisodeJSON разбирает JSON выпуска Rinse FM.
func ParseEpisodeJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var ep rinseEpisode
	if err := json.Unmarshal(data, &ep); err != nil {
		return nil, fmt.Errorf("разбор JSON Rinse FM: %w", err)
	}
	if ep.FileURL == "" {
		return nil, fmt.Errorf("аудиопоток Rinse FM %s не найден", id)
	}
	if ep.ID != "" {
		id = ep.ID
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      ep.Title,
		Duration:   ep.Duration,
		Thumbnail:  ep.Image,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "rinsefm",
		Formats: []model.Format{{
			ID:       "rinsefm-mp3",
			URL:      ep.FileURL,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  192,
		}},
	}, nil
}

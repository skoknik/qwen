// Package acast — экстрактор Acast shows.acast.com / play.acast.com (1-to-1 аналог yt_dlp/extractor/acast.py).
package acast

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

func (e *Extractor) Name() string { return "acast" }

func (e *Extractor) Domains() []string {
	return []string{"shows.acast.com", "play.acast.com", "embed.acast.com", "acast.com"}
}

var reAcastEpisode = regexp.MustCompile(`/(?:s/)?([^/]+)/(?:episodes/)?([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAcastEpisode.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reAcastEpisode.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь show/episode Acast из %s", u)
	}
	showSlug, epSlug := m[1], m[2]
	apiURL := "https://feeder.acast.com/api/v1/shows/" + url.PathEscape(showSlug) + "/episodes/" + url.PathEscape(epSlug)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Acast API: %w", err)
	}
	return ParseEpisodeJSON(raw, epSlug, u.String())
}

type acastEpisode struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"summary"`
	Duration    float64 `json:"duration"`
	Image       string  `json:"image"`
	URL         string  `json:"url"`
}

// ParseEpisodeJSON разбирает JSON feeder.acast.com/api/v1/shows/.../episodes/...
func ParseEpisodeJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var ep acastEpisode
	if err := json.Unmarshal(data, &ep); err != nil {
		return nil, fmt.Errorf("разбор JSON Acast: %w", err)
	}
	if ep.ID != "" {
		id = ep.ID
	}
	if ep.URL == "" {
		return nil, fmt.Errorf("аудиопоток Acast %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       ep.Title,
		Description: ep.Description,
		Duration:    ep.Duration,
		Thumbnail:   ep.Image,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "acast",
		Formats: []model.Format{{
			ID:       "acast-mp3",
			URL:      ep.URL,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  128,
		}},
	}, nil
}

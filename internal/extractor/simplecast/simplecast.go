// Package simplecast — экстрактор Simplecast player.simplecast.com / simplecast.com (1-to-1 аналог yt_dlp/extractor/simplecast.py).
package simplecast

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

func (e *Extractor) Name() string { return "simplecast" }

func (e *Extractor) Domains() []string {
	return []string{"player.simplecast.com", "simplecast.com", "www.simplecast.com", "embed.simplecast.com"}
}

var reSimplecastID = regexp.MustCompile(`/([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSimplecastID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reSimplecastID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь UUID Simplecast из %s", u)
	}
	id := m[1]
	apiURL := "https://api.simplecast.com/episodes/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Simplecast API: %w", err)
	}
	return ParseEpisodeJSON(raw, id, u.String())
}

type simplecastEpisode struct {
	ID            string  `json:"id"`
	Title         string  `json:"title"`
	Description   string  `json:"description"`
	Duration      float64 `json:"duration"`
	EnclosureURL  string  `json:"enclosure_url"`
	AudioFileURL  string  `json:"audio_file_url"`
	ImageURL      string  `json:"image_url"`
	Podcast       struct {
		Title string `json:"title"`
	} `json:"podcast"`
}

// ParseEpisodeJSON разбирает JSON api.simplecast.com/episodes/<uuid>.
func ParseEpisodeJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var ep simplecastEpisode
	if err := json.Unmarshal(data, &ep); err != nil {
		return nil, fmt.Errorf("разбор JSON Simplecast: %w", err)
	}
	id := ep.ID
	if id == "" {
		id = fallbackID
	}
	audioURL := ep.EnclosureURL
	if audioURL == "" {
		audioURL = ep.AudioFileURL
	}
	if audioURL == "" {
		return nil, fmt.Errorf("аудиофайл Simplecast %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       ep.Title,
		Description: ep.Description,
		Uploader:    ep.Podcast.Title,
		Duration:    ep.Duration,
		Thumbnail:   ep.ImageURL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "simplecast",
		Formats: []model.Format{{
			ID:       "mp3",
			URL:      audioURL,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  128,
		}},
	}, nil
}

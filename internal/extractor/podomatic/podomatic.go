// Package podomatic — экстрактор Podomatic podomatic.com (1-to-1 аналог yt_dlp/extractor/podomatic.py).
package podomatic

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

func (e *Extractor) Name() string { return "podomatic" }

func (e *Extractor) Domains() []string {
	return []string{"podomatic.com", "www.podomatic.com"}
}

var rePodomaticPath = regexp.MustCompile(`/podcasts/([^/]+)/episodes/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePodomaticPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := rePodomaticPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Podomatic из %s", u)
	}
	channel, epID := m[1], m[2]
	apiURL := fmt.Sprintf("https://%s.podomatic.com/v2/episodes/%s/embed_data.json", channel, epID)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Podomatic API: %w", err)
	}
	return ParseEmbedJSON(raw, epID, channel, u.String())
}

type podomaticEmbed struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Length      float64 `json:"length"`
	Image       string  `json:"imageLocation"`
	MediaURL    string  `json:"mediaLocation"`
	Streamer    string  `json:"streamer"`
}

// ParseEmbedJSON разбирает JSON embed_data.json Podomatic.
func ParseEmbedJSON(data []byte, epID, channel, pageURL string) (*model.VideoInfo, error) {
	var e podomaticEmbed
	if err := json.Unmarshal(data, &e); err != nil {
		return nil, fmt.Errorf("разбор JSON Podomatic: %w", err)
	}
	mediaURL := e.MediaURL
	if mediaURL == "" {
		return nil, fmt.Errorf("аудиофайл Podomatic %s не найден", epID)
	}
	return &model.VideoInfo{
		ID:          epID,
		Title:       e.Title,
		Description: e.Description,
		Uploader:    channel,
		Duration:    e.Length,
		Thumbnail:   e.Image,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "podomatic",
		Formats: []model.Format{{
			ID:       "mp3",
			URL:      mediaURL,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  128,
		}},
	}, nil
}

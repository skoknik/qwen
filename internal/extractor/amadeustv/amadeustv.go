// Package amadeustv — экстрактор Amadeus.tv amadeus.tv (1-to-1 аналог yt_dlp/extractor/amadeustv.py).
package amadeustv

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

func (e *Extractor) Name() string { return "amadeustv" }

func (e *Extractor) Domains() []string {
	return []string{"amadeus.tv", "www.amadeus.tv"}
}

var reAmadeusID = regexp.MustCompile(`/library/([a-f0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAmadeusID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "amadeustv"
	if m := reAmadeusID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := "https://api.amadeus.tv/v1/concerts/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("AmadeusTV API: %w", err)
	}
	return ParseConcertJSON(raw, id, u.String())
}

type amadeusConcert struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	StreamURL   string  `json:"streamUrl"`
}

// ParseConcertJSON разбирает JSON концерта Amadeus.tv.
func ParseConcertJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var c amadeusConcert
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("разбор JSON AmadeusTV: %w", err)
	}
	if c.StreamURL == "" {
		return nil, fmt.Errorf("поток AmadeusTV %s не найден", id)
	}
	if c.ID != "" {
		id = c.ID
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       c.Title,
		Description: c.Description,
		Duration:    c.Duration,
		Thumbnail:   c.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "amadeustv",
		Formats: []model.Format{{
			ID:       "amadeus-hls",
			URL:      c.StreamURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

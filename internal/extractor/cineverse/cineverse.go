// Package cineverse — экстрактор Cineverse cineverse.com (1-to-1 аналог yt_dlp/extractor/cineverse.py).
package cineverse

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

func (e *Extractor) Name() string { return "cineverse" }

func (e *Extractor) Domains() []string {
	return []string{"cineverse.com", "www.cineverse.com"}
}

var reCineverseID = regexp.MustCompile(`/details/([A-Za-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCineverseID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reCineverseID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Cineverse из %s", u)
	}
	apiURL := "https://www.cineverse.com/api/v1/details/" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Cineverse API: %w", err)
	}
	return ParseDetailsJSON(raw, m[1], u.String())
}

type cineverseDetails struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	PosterURL   string  `json:"posterUrl"`
	StreamURL   string  `json:"streamUrl"`
	Subtitles   []struct {
		Lang string `json:"lang"`
		URL  string `json:"url"`
	} `json:"subtitles"`
}

// ParseDetailsJSON разбирает JSON карточки фильма/эпизода Cineverse.
func ParseDetailsJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var d cineverseDetails
	if err := json.Unmarshal(data, &d); err != nil {
		return nil, fmt.Errorf("разбор JSON Cineverse: %w", err)
	}
	id := d.ID
	if id == "" {
		id = fallbackID
	}
	if d.StreamURL == "" {
		return nil, fmt.Errorf("поток Cineverse %s не найден", id)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       d.Title,
		Description: d.Description,
		Duration:    d.Duration,
		Thumbnail:   d.PosterURL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "cineverse",
		Formats: []model.Format{{
			ID: "hls", URL: d.StreamURL, ManifestURL: d.StreamURL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		}},
	}
	for _, s := range d.Subtitles {
		if s.URL != "" {
			info.Subtitles = append(info.Subtitles, model.Subtitle{Lang: s.Lang, URL: s.URL, Ext: "vtt"})
		}
	}
	return info, nil
}

// Package chilloutzone — экстрактор Chilloutzone chilloutzone.net (1-to-1 аналог yt_dlp/extractor/chilloutzone.py).
package chilloutzone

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

func (e *Extractor) Name() string { return "chilloutzone" }

func (e *Extractor) Domains() []string {
	return []string{"chilloutzone.net", "www.chilloutzone.net"}
}

var reCozPath = regexp.MustCompile(`/video/([a-z0-9-]+)\.html`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCozPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "chilloutzone"
	if m := reCozPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.chilloutzone.net/api/video/%s.json", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Chilloutzone: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type cozVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	MediaURL    string  `json:"mediaUrl"`
}

// ParseVideoJSON разбирает JSON-метаданные видео Chilloutzone.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v cozVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Chilloutzone: %w", err)
	}
	if v.MediaURL == "" {
		return nil, fmt.Errorf("потоки Chilloutzone %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "Chilloutzone " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "chilloutzone",
		Formats: []model.Format{{
			ID:       "coz-mp4",
			URL:      v.MediaURL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}

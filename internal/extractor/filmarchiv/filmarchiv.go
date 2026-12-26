// Package filmarchiv — экстрактор Filmarchiv Austria filmarchiv.at (1-to-1 аналог yt_dlp/extractor/filmarchiv.py).
package filmarchiv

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

func (e *Extractor) Name() string { return "filmarchiv" }

func (e *Extractor) Domains() []string {
	return []string{"filmarchiv.at", "www.filmarchiv.at", "on.filmarchiv.at"}
}

var reFilmarchivPath = regexp.MustCompile(`/(?:film|detail|player)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reFilmarchivPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "filmarchiv"
	if m := reFilmarchivPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://on.filmarchiv.at/api/v1/films/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Filmarchiv: %w", err)
	}
	return ParseFilmJSON(raw, id, u.String())
}

type filmarchivItem struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	StreamURL   string  `json:"stream_url"`
}

// ParseFilmJSON разбирает JSON-описание архивного фильма Filmarchiv Austria.
func ParseFilmJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var item filmarchivItem
	if err := json.Unmarshal([]byte(raw), &item); err != nil {
		return nil, fmt.Errorf("разбор JSON Filmarchiv: %w", err)
	}
	if item.StreamURL == "" {
		return nil, fmt.Errorf("поток Filmarchiv %s не найден", id)
	}
	title := item.Title
	if title == "" {
		title = "Filmarchiv " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: item.Description,
		Duration:    item.Duration,
		Thumbnail:   item.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "filmarchiv",
		Formats: []model.Format{{
			ID:       "filmarchiv-hls",
			URL:      item.StreamURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

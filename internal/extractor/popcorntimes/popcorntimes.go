// Package popcorntimes — экстрактор Popcorntimes popcorntimes.tv (1-to-1 аналог yt_dlp/extractor/popcorntimes.py).
package popcorntimes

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

func (e *Extractor) Name() string { return "popcorntimes" }

func (e *Extractor) Domains() []string {
	return []string{"popcorntimes.tv", "www.popcorntimes.tv"}
}

var reMovieID = regexp.MustCompile(`/[^/]+/m/([A-Za-z0-9]+)/`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMovieID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "popcorntimes"
	if m := reMovieID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://popcorntimes.tv/api/movie/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Popcorntimes: %w", err)
	}
	return ParseMovieJSON(raw, id, u.String())
}

type ptMovie struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	MP4         string  `json:"mp4"`
	HLS         string  `json:"hls"`
}

// ParseMovieJSON разбирает JSON-метаданные фильма Popcorntimes.
func ParseMovieJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var m ptMovie
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, fmt.Errorf("разбор JSON Popcorntimes: %w", err)
	}
	var formats []model.Format
	if m.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "pt-hls",
			URL:      m.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if m.MP4 != "" {
		formats = append(formats, model.Format{
			ID:       "pt-mp4",
			URL:      m.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Popcorntimes %s не найдены", id)
	}
	title := m.Title
	if title == "" {
		title = "Popcorntimes " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: m.Description,
		Duration:    m.Duration,
		Thumbnail:   m.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "popcorntimes",
		Formats:     formats,
	}, nil
}

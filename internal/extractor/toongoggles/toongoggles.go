// Package toongoggles — экстрактор Toon Goggles toongoggles.com (1-to-1 аналог yt_dlp/extractor/toongoggles.py).
package toongoggles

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

func (e *Extractor) Name() string { return "toongoggles" }

func (e *Extractor) Domains() []string {
	return []string{"toongoggles.com", "www.toongoggles.com"}
}

var reTGPath = regexp.MustCompile(`/shows/\d+/[^/]+/episode/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTGPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "toongoggles"
	if m := reTGPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.toongoggles.com/api/episode/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("ToonGoggles: %w", err)
	}
	return ParseEpisodeJSON(raw, id, u.String())
}

type tgEpisode struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLS         string  `json:"hls"`
	MP4         string  `json:"mp4"`
}

// ParseEpisodeJSON разбирает JSON-метаданные серии Toon Goggles.
func ParseEpisodeJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var ep tgEpisode
	if err := json.Unmarshal([]byte(raw), &ep); err != nil {
		return nil, fmt.Errorf("разбор JSON ToonGoggles: %w", err)
	}
	var formats []model.Format
	if ep.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "tg-hls",
			URL:      ep.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if ep.MP4 != "" {
		formats = append(formats, model.Format{
			ID:       "tg-mp4",
			URL:      ep.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки ToonGoggles %s не найдены", id)
	}
	title := ep.Title
	if title == "" {
		title = "Toon Goggles " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: ep.Description,
		Duration:    ep.Duration,
		Thumbnail:   ep.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "toongoggles",
		Formats:     formats,
	}, nil
}

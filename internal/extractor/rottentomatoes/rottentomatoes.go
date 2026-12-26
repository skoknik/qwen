// Package rottentomatoes — экстрактор Rotten Tomatoes rottentomatoes.com (1-to-1 аналог yt_dlp/extractor/rottentomatoes.py).
package rottentomatoes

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

func (e *Extractor) Name() string { return "rottentomatoes" }

func (e *Extractor) Domains() []string {
	return []string{"rottentomatoes.com", "www.rottentomatoes.com"}
}

var (
	reRTPath = regexp.MustCompile(`/(?:m|tv)/[^/]+/trailers/([a-zA-Z0-9]+)`)
	reRTJSON = regexp.MustCompile(`(?s)<script[^>]+id="videos-json"[^>]*>(\[.*?\]|\{.*?\})</script>`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRTPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reRTPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Rotten Tomatoes из %s", u)
	}
	raw, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("Rotten Tomatoes HTML: %w", err)
	}
	jm := reRTJSON.FindSubmatch(raw)
	if jm == nil {
		return nil, fmt.Errorf("JSON трейлера Rotten Tomatoes %s не найден", m[1])
	}
	return ParseTrailerJSON(jm[1], m[1], u.String())
}

type rtTrailer struct {
	PublicID    string  `json:"publicId"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Image       string  `json:"image"`
	File        string  `json:"file"`
}

// ParseTrailerJSON разбирает JSON трейлера Rotten Tomatoes.
func ParseTrailerJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var tr rtTrailer
	if err := json.Unmarshal(data, &tr); err != nil {
		return nil, fmt.Errorf("разбор JSON Rotten Tomatoes: %w", err)
	}
	id := tr.PublicID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       tr.Title,
		Description: tr.Description,
		Duration:    tr.Duration,
		Thumbnail:   tr.Image,
		Uploader:    "Rotten Tomatoes",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "rottentomatoes",
	}
	if tr.File != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: tr.File, ManifestURL: tr.File,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Rotten Tomatoes %s не найдены", id)
	}
	return info, nil
}

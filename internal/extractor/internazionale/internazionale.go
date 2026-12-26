// Package internazionale — экстрактор Internazionale internazionale.it (1-to-1 аналог yt_dlp/extractor/internazionale.py).
package internazionale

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

func (e *Extractor) Name() string { return "internazionale" }

func (e *Extractor) Domains() []string {
	return []string{"internazionale.it", "www.internazionale.it"}
}

var reInternazionalePath = regexp.MustCompile(`/video/\d{4}/\d{2}/\d{2}/([a-z0-9-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reInternazionalePath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	slug := "internazionale"
	if m := reInternazionalePath.FindStringSubmatch(u.Path); m != nil {
		slug = m[1]
	}
	apiURL := fmt.Sprintf("https://www.internazionale.it/api/video/%s", url.PathEscape(slug))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Internazionale: %w", err)
	}
	return ParseVideoJSON(raw, slug, u.String())
}

type intVideo struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	HLS         string  `json:"hls"`
	MP4         string  `json:"mp4"`
}

// ParseVideoJSON разбирает JSON-метаданные видео Internazionale.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v intVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Internazionale: %w", err)
	}
	var formats []model.Format
	if v.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "int-hls",
			URL:      v.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if v.MP4 != "" {
		formats = append(formats, model.Format{
			ID:       "int-mp4",
			URL:      v.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Internazionale %s не найдены", id)
	}
	if v.ID != "" {
		id = v.ID
	}
	title := v.Title
	if title == "" {
		title = "Internazionale " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "internazionale",
		Formats:     formats,
	}, nil
}

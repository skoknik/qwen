// Package trunews — экстрактор TruNews trunews.com (1-to-1 аналог yt_dlp/extractor/trunews.py).
package trunews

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

func (e *Extractor) Name() string { return "trunews" }

func (e *Extractor) Domains() []string {
	return []string{"trunews.com", "www.trunews.com"}
}

var reTruPath = regexp.MustCompile(`/stream/([a-z0-9-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTruPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	slug := "trunews"
	if m := reTruPath.FindStringSubmatch(u.Path); m != nil {
		slug = m[1]
	}
	apiURL := fmt.Sprintf("https://www.trunews.com/api/stream/%s", url.PathEscape(slug))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("TruNews: %w", err)
	}
	return ParseStreamJSON(raw, slug, u.String())
}

type truStream struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLS         string  `json:"hls"`
	MP4         string  `json:"mp4"`
}

// ParseStreamJSON разбирает JSON-метаданные выпуска TruNews.
func ParseStreamJSON(raw, slug, pageURL string) (*model.VideoInfo, error) {
	var s truStream
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return nil, fmt.Errorf("разбор JSON TruNews: %w", err)
	}
	id := slug
	if s.ID != "" {
		id = s.ID
	}
	var formats []model.Format
	if s.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "tru-hls",
			URL:      s.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if s.MP4 != "" {
		formats = append(formats, model.Format{
			ID:       "tru-mp4",
			URL:      s.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки TruNews %s не найдены", id)
	}
	title := s.Title
	if title == "" {
		title = "TruNews " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: s.Description,
		Duration:    s.Duration,
		Thumbnail:   s.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "trunews",
		Formats:     formats,
	}, nil
}

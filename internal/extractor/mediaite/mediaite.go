// Package mediaite — экстрактор Mediaite mediaite.com (1-to-1 аналог yt_dlp/extractor/mediaite.py).
package mediaite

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

func (e *Extractor) Name() string { return "mediaite" }

func (e *Extractor) Domains() []string {
	return []string{"mediaite.com", "www.mediaite.com"}
}

var reMediaitePath = regexp.MustCompile(`/(?:tv|news|politics|media)/([a-z0-9-]+)/?$`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMediaitePath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	slug := "mediaite"
	if m := reMediaitePath.FindStringSubmatch(u.Path); m != nil {
		slug = m[1]
	}
	apiURL := fmt.Sprintf("https://www.mediaite.com/wp-json/mediaite/v1/video/%s", url.PathEscape(slug))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Mediaite: %w", err)
	}
	return ParseVideoJSON(raw, slug, u.String())
}

type mediaiteVideo struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLS         string  `json:"hls"`
	MP4         string  `json:"mp4"`
}

// ParseVideoJSON разбирает JSON-метаданные ролика Mediaite.
func ParseVideoJSON(raw, slug, pageURL string) (*model.VideoInfo, error) {
	var v mediaiteVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Mediaite: %w", err)
	}
	id := slug
	if v.ID != "" {
		id = v.ID
	}
	var formats []model.Format
	if v.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "mediaite-hls",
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
			ID:       "mediaite-mp4",
			URL:      v.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Mediaite %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "Mediaite " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "mediaite",
		Formats:     formats,
	}, nil
}

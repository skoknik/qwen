// Package thisoldhouse — экстрактор This Old House thisoldhouse.com (1-to-1 аналог yt_dlp/extractor/thisoldhouse.py).
package thisoldhouse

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

func (e *Extractor) Name() string { return "thisoldhouse" }

func (e *Extractor) Domains() []string {
	return []string{"thisoldhouse.com", "www.thisoldhouse.com"}
}

var reTOHPath = regexp.MustCompile(`/(?:watch|how-to|this-old-house|ask-this-old-house)/(\d+)/([a-z0-9-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTOHPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "toh"
	if m := reTOHPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.thisoldhouse.com/api/video/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("ThisOldHouse: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type tohVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLS         string  `json:"hls"`
	MP4         string  `json:"mp4"`
}

// ParseVideoJSON разбирает JSON-метаданные эпизода This Old House.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v tohVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON ThisOldHouse: %w", err)
	}
	var formats []model.Format
	if v.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "toh-hls",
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
			ID:       "toh-mp4",
			URL:      v.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки ThisOldHouse %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "This Old House " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "thisoldhouse",
		Formats:     formats,
	}, nil
}

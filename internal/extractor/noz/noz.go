// Package noz — экстрактор Neue Osnabrücker Zeitung noz.de (1-to-1 аналог yt_dlp/extractor/noz.py).
package noz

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

func (e *Extractor) Name() string { return "noz" }

func (e *Extractor) Domains() []string {
	return []string{"noz.de", "www.noz.de", "shz.de", "www.shz.de"}
}

var reNozID = regexp.MustCompile(`/video/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNozID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "noz"
	if m := reNozID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.noz.de/api/video/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Noz: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type nozVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLS         string  `json:"hls"`
	MP4         string  `json:"mp4"`
}

// ParseVideoJSON разбирает JSON-метаданные видео NOZ / SHZ.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v nozVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Noz: %w", err)
	}
	var formats []model.Format
	if v.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "noz-hls",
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
			ID:       "noz-mp4",
			URL:      v.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Noz %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "NOZ " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "noz",
		Formats:     formats,
	}, nil
}

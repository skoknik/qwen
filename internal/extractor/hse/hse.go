// Package hse — экстрактор HSE24 / HSE Show hse.de (1-to-1 аналог yt_dlp/extractor/hse.py).
package hse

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

func (e *Extractor) Name() string { return "hse" }

func (e *Extractor) Domains() []string {
	return []string{"hse.de", "www.hse.de", "hse24.de"}
}

var reHSEShow = regexp.MustCompile(`/dpl/c/tv-shows/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reHSEShow.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "hse"
	if m := reHSEShow.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.hse.de/ext-api/app/1/shows/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("HSE: %w", err)
	}
	return ParseShowJSON(raw, id, u.String())
}

type hseShow struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLS         string  `json:"hls"`
	MP4         string  `json:"mp4"`
}

// ParseShowJSON разбирает JSON-метаданные передачи HSE.de.
func ParseShowJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var s hseShow
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return nil, fmt.Errorf("разбор JSON HSE: %w", err)
	}
	var formats []model.Format
	if s.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "hse-hls",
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
			ID:       "hse-mp4",
			URL:      s.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки HSE %s не найдены", id)
	}
	title := s.Title
	if title == "" {
		title = "HSE " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: s.Description,
		Duration:    s.Duration,
		Thumbnail:   s.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "hse",
		Formats:     formats,
	}, nil
}

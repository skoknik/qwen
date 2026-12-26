// Package screen9 — экстрактор Screen9 screen9.com (1-to-1 аналог yt_dlp/extractor/screen9.py).
package screen9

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

func (e *Extractor) Name() string { return "screen9" }

func (e *Extractor) Domains() []string {
	return []string{"screen9.com", "play.screen9.tv", "api.screen9.com"}
}

var reScreen9ID = regexp.MustCompile(`/media/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reScreen9ID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "screen9"
	if m := reScreen9ID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://api.screen9.com/v1/media/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Screen9: %w", err)
	}
	return ParseMediaJSON(raw, id, u.String())
}

type screen9Media struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	HLSURL      string  `json:"hls_url"`
	MP4URL      string  `json:"mp4_url"`
}

// ParseMediaJSON разбирает JSON-метаданные Screen9.
func ParseMediaJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var m screen9Media
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, fmt.Errorf("разбор JSON Screen9: %w", err)
	}
	var formats []model.Format
	if m.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "screen9-hls",
			URL:      m.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if m.MP4URL != "" {
		formats = append(formats, model.Format{
			ID:       "screen9-mp4",
			URL:      m.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Screen9 %s не найдены", id)
	}
	title := m.Title
	if title == "" {
		title = "Screen9 " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: m.Description,
		Duration:    m.Duration,
		Thumbnail:   m.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "screen9",
		Formats:     formats,
	}, nil
}

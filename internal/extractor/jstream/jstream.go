// Package jstream — экстрактор J-Stream Equipmedia eqd.jp (1-to-1 аналог yt_dlp/extractor/jstream.py).
package jstream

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

func (e *Extractor) Name() string { return "jstream" }

func (e *Extractor) Domains() []string {
	return []string{"ssl-cache.stream.ne.jp", "eqd.jp", "stream.ne.jp"}
}

var reJStreamPath = regexp.MustCompile(`/www\d+/([a-z0-9]+)/([a-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reJStreamPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	pub, mid := "jstream", "0"
	if m := reJStreamPath.FindStringSubmatch(u.Path); m != nil {
		pub, mid = m[1], m[2]
	}
	apiURL := fmt.Sprintf("https://ssl-cache.stream.ne.jp/www50/%s/jmc_pub/jmc_api/%s.json", url.PathEscape(pub), url.PathEscape(mid))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("JStream: %w", err)
	}
	return ParseMediaJSON(raw, mid, u.String())
}

type jstreamMedia struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLS         string  `json:"hls"`
	MP4         string  `json:"mp4"`
}

// ParseMediaJSON разбирает JSON-метаданные J-Stream Equipmedia.
func ParseMediaJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var m jstreamMedia
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, fmt.Errorf("разбор JSON JStream: %w", err)
	}
	var formats []model.Format
	if m.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "jstream-hls",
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
			ID:       "jstream-mp4",
			URL:      m.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки JStream %s не найдены", id)
	}
	title := m.Title
	if title == "" {
		title = "J-Stream " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: m.Description,
		Duration:    m.Duration,
		Thumbnail:   m.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "jstream",
		Formats:     formats,
	}, nil
}

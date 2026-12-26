// Package expressen — экстрактор Expressen TV expressen.se (1-to-1 аналог yt_dlp/extractor/expressen.py).
package expressen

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

func (e *Extractor) Name() string { return "expressen" }

func (e *Extractor) Domains() []string {
	return []string{"expressen.se", "www.expressen.se", "di.se", "www.di.se"}
}

var reExpressenPath = regexp.MustCompile(`/tv/[^/?#]+/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reExpressenPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "expressen"
	if m := reExpressenPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Expressen: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var reExpressenData = regexp.MustCompile(`data-video-tracking-info='(\{.*?\})'|window\.__VIDEO_DATA__\s*=\s*(\{.*?\});`)

type expressenVideo struct {
	VideoID          string  `json:"videoId"`
	Title            string  `json:"title"`
	Description      string  `json:"description"`
	VideoTotalSeconds float64 `json:"videoTotalSeconds"`
	Image            string  `json:"image"`
	StreamURL        string  `json:"streamUrl"`
}

// ParsePageHTML разбирает JSON видеоданных Expressen TV.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	m := reExpressenData.FindStringSubmatch(htmlDoc)
	if m == nil {
		return nil, fmt.Errorf("видеоданные Expressen %s не найдены", id)
	}
	raw := m[1]
	if raw == "" {
		raw = m[2]
	}
	var v expressenVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Expressen: %w", err)
	}
	if v.StreamURL == "" {
		return nil, fmt.Errorf("поток Expressen %s не найден", id)
	}
	if v.VideoID != "" {
		id = v.VideoID
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    v.VideoTotalSeconds,
		Thumbnail:   v.Image,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "expressen",
		Formats: []model.Format{{
			ID:       "expressen-hls",
			URL:      v.StreamURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

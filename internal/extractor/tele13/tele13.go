// Package tele13 — экстрактор Tele13 t13.cl (1-to-1 аналог yt_dlp/extractor/tele13.py).
package tele13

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

func (e *Extractor) Name() string { return "tele13" }

func (e *Extractor) Domains() []string {
	return []string{"t13.cl", "www.t13.cl"}
}

var reT13Path = regexp.MustCompile(`/videos/[^/?#]+/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reT13Path.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "tele13"
	if m := reT13Path.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Tele13: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var reT13JSON = regexp.MustCompile(`(?s)<script[^>]+type="application/ld\+json"[^>]*>(\{.*?"VideoObject".*?\})</script>`)

type t13LD struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	ThumbnailURL string `json:"thumbnailUrl"`
	ContentURL   string `json:"contentUrl"`
}

// ParsePageHTML разбирает JSON-LD VideoObject Tele13.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	m := reT13JSON.FindStringSubmatch(htmlDoc)
	if m == nil {
		return nil, fmt.Errorf("видео Tele13 %s не найдено", id)
	}
	var ld t13LD
	if err := json.Unmarshal([]byte(m[1]), &ld); err != nil {
		return nil, fmt.Errorf("разбор JSON-LD Tele13: %w", err)
	}
	if ld.ContentURL == "" {
		return nil, fmt.Errorf("поток Tele13 %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       ld.Name,
		Description: ld.Description,
		Thumbnail:   ld.ThumbnailURL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "tele13",
		Formats: []model.Format{{
			ID:       "tele13-hls",
			URL:      ld.ContentURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}

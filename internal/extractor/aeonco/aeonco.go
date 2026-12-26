// Package aeonco — экстрактор Aeon aeon.co (1-to-1 аналог yt_dlp/extractor/aeonco.py).
package aeonco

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

func (e *Extractor) Name() string { return "aeonco" }

func (e *Extractor) Domains() []string {
	return []string{"aeon.co", "www.aeon.co"}
}

var reAeonPath = regexp.MustCompile(`/videos/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAeonPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "aeonco"
	if m := reAeonPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Aeon: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var reAeonLD = regexp.MustCompile(`(?s)<script[^>]+type="application/ld\+json"[^>]*>(\{.*?"VideoObject".*?\})</script>`)

type aeonLD struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	ThumbnailURL string `json:"thumbnailUrl"`
	EmbedURL     string `json:"embedUrl"`
	ContentURL   string `json:"contentUrl"`
}

// ParsePageHTML разбирает JSON-LD VideoObject страницы Aeon.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	m := reAeonLD.FindStringSubmatch(htmlDoc)
	if m == nil {
		return nil, fmt.Errorf("видео Aeon %s не найдено", id)
	}
	var ld aeonLD
	if err := json.Unmarshal([]byte(m[1]), &ld); err != nil {
		return nil, fmt.Errorf("разбор JSON-LD Aeon: %w", err)
	}
	streamURL := ld.ContentURL
	if streamURL == "" {
		streamURL = ld.EmbedURL
	}
	if streamURL == "" {
		return nil, fmt.Errorf("поток Aeon %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       ld.Name,
		Description: ld.Description,
		Thumbnail:   ld.ThumbnailURL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "aeonco",
		Formats: []model.Format{{
			ID:       "aeon-video",
			URL:      streamURL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

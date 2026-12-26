// Package newsy — экстрактор Scripps News / Newsy newsy.com (1-to-1 аналог yt_dlp/extractor/newsy.py).
package newsy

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

func (e *Extractor) Name() string { return "newsy" }

func (e *Extractor) Domains() []string {
	return []string{"newsy.com", "www.newsy.com", "scrippsnews.com", "www.scrippsnews.com"}
}

var reNewsyPath = regexp.MustCompile(`/stories/([^/?#]+)`)
var reNewsyLD = regexp.MustCompile(`<script[^>]+type=["']application/ld\+json["'][^>]*>([\s\S]*?)</script>`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNewsyPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reNewsyPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Newsy из %s", u)
	}
	id := m[1]
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка Newsy: %w", err)
	}
	lm := reNewsyLD.FindSubmatch(page)
	if lm == nil {
		return nil, fmt.Errorf("JSON-LD Newsy %s не найден", id)
	}
	return ParseLDJSON(lm[1], id, u.String())
}

type newsyLD struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	ThumbnailURL string `json:"thumbnailUrl"`
	ContentURL   string `json:"contentUrl"`
}

// ParseLDJSON разбирает JSON-LD видео Scripps News / Newsy.
func ParseLDJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var doc newsyLD
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("разбор JSON-LD Newsy: %w", err)
	}
	if doc.ContentURL == "" {
		return nil, fmt.Errorf("поток Newsy %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       doc.Name,
		Description: doc.Description,
		Thumbnail:   doc.ThumbnailURL,
		Uploader:    "Scripps News",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "newsy",
		Formats: []model.Format{{
			ID:       "mp4",
			URL:      doc.ContentURL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}

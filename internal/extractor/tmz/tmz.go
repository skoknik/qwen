// Package tmz — экстрактор TMZ tmz.com (1-to-1 аналог yt_dlp/extractor/tmz.py).
package tmz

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

func (e *Extractor) Name() string { return "tmz" }

func (e *Extractor) Domains() []string {
	return []string{"tmz.com", "www.tmz.com"}
}

var reTMZID = regexp.MustCompile(`/watch/([0-9a-zA-Z_-]+)`)
var reTMZLD = regexp.MustCompile(`<script[^>]+type=["']application/ld\+json["'][^>]*>([\s\S]*?)</script>`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTMZID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reTMZID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID TMZ из %s", u)
	}
	id := m[1]
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка TMZ: %w", err)
	}
	lm := reTMZLD.FindSubmatch(page)
	if lm == nil {
		return nil, fmt.Errorf("JSON-LD TMZ %s не найден", id)
	}
	return ParseLDJSON(lm[1], id, u.String())
}

type tmzLD struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	ThumbnailURL string `json:"thumbnailUrl"`
	ContentURL   string `json:"contentUrl"`
}

// ParseLDJSON разбирает JSON-LD видео TMZ.
func ParseLDJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var doc tmzLD
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("разбор JSON-LD TMZ: %w", err)
	}
	if doc.ContentURL == "" {
		return nil, fmt.Errorf("поток TMZ %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       doc.Name,
		Description: doc.Description,
		Thumbnail:   doc.ThumbnailURL,
		Uploader:    "TMZ",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "tmz",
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

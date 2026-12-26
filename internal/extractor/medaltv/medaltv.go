// Package medaltv — экстрактор игровых клипов Medal.tv medal.tv (1-to-1 аналог yt_dlp/extractor/medaltv.py).
package medaltv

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

func (e *Extractor) Name() string { return "medaltv" }

func (e *Extractor) Domains() []string {
	return []string{"medal.tv", "www.medal.tv"}
}

var reMedalClip = regexp.MustCompile(`/clips/([A-Za-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMedalClip.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reMedalClip.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID клипа Medal.tv из %s", u)
	}
	body, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("Medal.tv HTML: %w", err)
	}
	return ParseHydrationHTML(body, m[1], u.String())
}

var reMedalJSON = regexp.MustCompile(`(?s)<script[^>]+type="application/ld\+json"[^>]*>(\{.*?"VideoObject".*?\})</script>`)

type medalLD struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	ThumbnailURL string `json:"thumbnailUrl"`
	ContentURL   string `json:"contentUrl"`
	Author       struct {
		Name string `json:"name"`
	} `json:"author"`
}

// ParseHydrationHTML извлекает VideoObject JSON-LD клипа Medal.tv.
func ParseHydrationHTML(html []byte, id, pageURL string) (*model.VideoInfo, error) {
	m := reMedalJSON.FindSubmatch(html)
	if m == nil {
		return nil, fmt.Errorf("метаданные Medal.tv %s не найдены", id)
	}
	var ld medalLD
	if err := json.Unmarshal(m[1], &ld); err != nil {
		return nil, fmt.Errorf("разбор JSON-LD Medal.tv: %w", err)
	}
	if ld.ContentURL == "" {
		return nil, fmt.Errorf("видеофайл Medal.tv %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       ld.Name,
		Description: ld.Description,
		Uploader:    ld.Author.Name,
		Thumbnail:   ld.ThumbnailURL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "medaltv",
		Formats: []model.Format{{
			ID: "mp4", URL: ld.ContentURL,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10800,
		}},
	}, nil
}

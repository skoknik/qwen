// Package elpais — экстрактор El País elpais.com (1-to-1 аналог yt_dlp/extractor/elpais.py).
package elpais

import (
	"context"
	"fmt"
	"net/url"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "elpais" }

func (e *Extractor) Domains() []string {
	return []string{"elpais.com", "www.elpais.com"}
}

var reElPaisPath = regexp.MustCompile(`/videos?/\d{4}-\d{2}-\d{2}/([^/?#]+)\.html`)
var reElPaisSrc = regexp.MustCompile(`(?:urlVideo|contentUrl)['"]?\s*[:=]\s*['"](https?://[^'"]+\.(?:mp4|m3u8)[^'"]*)['"]`)
var reElPaisTitle = regexp.MustCompile(`<meta[^>]+property=["']og:title["'][^>]+content=["']([^"']+)["']`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reElPaisPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reElPaisPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID El País из %s", u)
	}
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка El País: %w", err)
	}
	return ParseHTML(page, m[1], u.String())
}

// ParseHTML извлекает видеопоток со страницы El País.
func ParseHTML(html []byte, id, pageURL string) (*model.VideoInfo, error) {
	sm := reElPaisSrc.FindSubmatch(html)
	if sm == nil {
		return nil, fmt.Errorf("видеопоток El País %s не найден", id)
	}
	src := string(sm[1])
	title := id
	if tm := reElPaisTitle.FindSubmatch(html); tm != nil {
		title = string(tm[1])
	}
	proto := "https"
	if regexp.MustCompile(`\.m3u8`).MatchString(src) {
		proto = "m3u8"
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   "El País",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "elpais",
		Formats: []model.Format{{
			ID:       proto,
			URL:      src,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}

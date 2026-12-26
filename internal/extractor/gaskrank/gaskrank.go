// Package gaskrank — экстрактор Gaskrank gaskrank.tv (1-to-1 аналог yt_dlp/extractor/gaskrank.py).
package gaskrank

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

func (e *Extractor) Name() string { return "gaskrank" }

func (e *Extractor) Domains() []string {
	return []string{"gaskrank.tv", "www.gaskrank.tv"}
}

var (
	reGaskrankPath = regexp.MustCompile(`/tv/[^/]+/([a-z0-9-]+)\.htm`)
	reMP4          = regexp.MustCompile(`["'](https?://[^"']+\.mp4[^"']*)["']`)
	reTitle        = regexp.MustCompile(`<meta[^>]+property=["']og:title["'][^>]+content=["']([^"']+)["']`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reGaskrankPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "gaskrank"
	if m := reGaskrankPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	raw, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Gaskrank: %w", err)
	}
	return ParseHTML(raw, id, u.String())
}

// ParseHTML извлекает MP4-поток и заголовок со страницы Gaskrank.
func ParseHTML(html, id, pageURL string) (*model.VideoInfo, error) {
	m := reMP4.FindStringSubmatch(html)
	if m == nil {
		return nil, fmt.Errorf("MP4-поток Gaskrank %s не найден", id)
	}
	title := "Gaskrank " + id
	if tm := reTitle.FindStringSubmatch(html); tm != nil && tm[1] != "" {
		title = tm[1]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "gaskrank",
		Formats: []model.Format{{
			ID:       "gaskrank-mp4",
			URL:      m[1],
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}

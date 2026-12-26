// Package plyr — экстрактор Plyr HTML5 Video Embed (1-to-1 аналог yt_dlp/extractor/plyr.py).
package plyr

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

func (e *Extractor) Name() string { return "plyr" }

func (e *Extractor) Domains() []string {
	return []string{"plyr.io", "cdn.plyr.io"}
}

var (
	rePlyrPath   = regexp.MustCompile(`/embed/([a-zA-Z0-9_-]+)`)
	rePlyrSource = regexp.MustCompile(`src=["'](https?://[^"']+\.(?:m3u8|mp4|webm))["']`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePlyrPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "plyr"
	if m := rePlyrPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	html, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Plyr: %w", err)
	}
	return ParseEmbedHTML(html, id, u.String())
}

// ParseEmbedHTML извлекает видеоисточник из HTML-контейнера Plyr.
func ParseEmbedHTML(html, id, pageURL string) (*model.VideoInfo, error) {
	m := rePlyrSource.FindStringSubmatch(html)
	if m == nil {
		return nil, fmt.Errorf("источник Plyr %s не найден", id)
	}
	src := m[1]
	ext := "mp4"
	proto := "https"
	if regexp.MustCompile(`\.m3u8$`).MatchString(src) {
		ext = "m3u8"
		proto = "m3u8_native"
	} else if regexp.MustCompile(`\.webm$`).MatchString(src) {
		ext = "webm"
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      "Plyr " + id,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "plyr",
		Formats: []model.Format{{
			ID:       "plyr-" + ext,
			URL:      src,
			Ext:      ext,
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

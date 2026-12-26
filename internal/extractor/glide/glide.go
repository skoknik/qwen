// Package glide — экстрактор Glide Video Message share.glide.me (1-to-1 аналог yt_dlp/extractor/glide.py).
package glide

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

func (e *Extractor) Name() string { return "glide" }

func (e *Extractor) Domains() []string {
	return []string{"share.glide.me", "glide.me"}
}

var (
	reGlideID    = regexp.MustCompile(`^/([a-zA-Z0-9_-]{6,})$`)
	reGlideVideo = regexp.MustCompile(`<source[^>]+src=["'](https?://[^"']+\.mp4[^"']*)["']`)
	reGlideTitle = regexp.MustCompile(`<title>([^<]+)</title>`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reGlideID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "glide"
	if m := reGlideID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	html, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Glide: %w", err)
	}
	return ParseShareHTML(html, id, u.String())
}

// ParseShareHTML извлекает MP4-сообщение из HTML-страницы share.glide.me.
func ParseShareHTML(html, id, pageURL string) (*model.VideoInfo, error) {
	m := reGlideVideo.FindStringSubmatch(html)
	if m == nil {
		return nil, fmt.Errorf("видео Glide %s не найдено", id)
	}
	title := "Glide " + id
	if tm := reGlideTitle.FindStringSubmatch(html); tm != nil && tm[1] != "" {
		title = tm[1]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "glide",
		Formats: []model.Format{{
			ID:       "glide-mp4",
			URL:      m[1],
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}

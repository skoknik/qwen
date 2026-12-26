// Package xminus — экстрактор X-Minus x-minus.me (1-to-1 аналог yt_dlp/extractor/xminus.py).
package xminus

import (
	"context"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "xminus" }

func (e *Extractor) Domains() []string {
	return []string{"x-minus.me", "x-minus.pro", "www.x-minus.me"}
}

var (
	reXMinusID    = regexp.MustCompile(`/track/(\d+)`)
	reXMinusTitle = regexp.MustCompile(`(?i)<h1[^>]*>([^<]+)</h1>`)
	reXMinusMP3   = regexp.MustCompile(`https?://[^"'\s<>]+\.mp3(?:\?[^"'\s<>]*)?`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reXMinusID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "xminus"
	if m := reXMinusID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	body, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("XMinus: %w", err)
	}
	return ParsePage(body, id, u.String())
}

// ParsePage извлекает минусовку и название трека со страницы X-Minus.
func ParsePage(body, id, pageURL string) (*model.VideoInfo, error) {
	mp3 := reXMinusMP3.FindString(body)
	if mp3 == "" {
		return nil, fmt.Errorf("аудиофайл XMinus %s не найден", id)
	}
	title := "X-Minus " + id
	if m := reXMinusTitle.FindStringSubmatch(body); m != nil && strings.TrimSpace(m[1]) != "" {
		title = html.UnescapeString(strings.TrimSpace(m[1]))
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "xminus",
		Formats: []model.Format{{
			ID:       "xminus-mp3",
			URL:      html.UnescapeString(mp3),
			Ext:      "mp3",
			Protocol: "https",
			HasAudio: true,
			Quality:  320,
		}},
	}, nil
}

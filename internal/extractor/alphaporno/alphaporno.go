// Package alphaporno — экстрактор AlphaPorno alphaporno.com (1-to-1 аналог yt_dlp/extractor/alphaporno.py).
package alphaporno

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

func (e *Extractor) Name() string { return "alphaporno" }

func (e *Extractor) Domains() []string {
	return []string{"alphaporno.com", "www.alphaporno.com"}
}

var (
	reAlphaSlug = regexp.MustCompile(`/videos/([A-Za-z0-9_-]+)`)
	reAlphaOG   = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:title["'][^>]+content=["']([^"']+)["']`)
	reAlphaSrc  = regexp.MustCompile(`https?://[^"'\s<>]+\.(?:mp4|m3u8)(?:\?[^"'\s<>]*)?`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAlphaSlug.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "alphaporno"
	if m := reAlphaSlug.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	body, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("AlphaPorno: %w", err)
	}
	return ParsePage(body, id, u.String())
}

// ParsePage разбирает HTML-страницу AlphaPorno и извлекает видеопоток.
func ParsePage(body, id, pageURL string) (*model.VideoInfo, error) {
	src := reAlphaSrc.FindString(body)
	if src == "" {
		return nil, fmt.Errorf("поток AlphaPorno %s не найден", id)
	}
	ext, proto := "mp4", "https"
	if strings.Contains(src, ".m3u8") {
		ext, proto = "m3u8", "m3u8_native"
	}
	title := "AlphaPorno " + id
	if m := reAlphaOG.FindStringSubmatch(body); m != nil && strings.TrimSpace(m[1]) != "" {
		title = html.UnescapeString(strings.TrimSpace(m[1]))
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		AgeLimit:   18,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "alphaporno",
		Formats: []model.Format{{
			ID:       "alphaporno-" + ext,
			URL:      html.UnescapeString(src),
			Ext:      ext,
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}

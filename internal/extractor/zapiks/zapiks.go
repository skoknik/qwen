// Package zapiks — экстрактор Zapiks zapiks.fr (1-to-1 аналог yt_dlp/extractor/zapiks.py).
package zapiks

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

func (e *Extractor) Name() string { return "zapiks" }

func (e *Extractor) Domains() []string {
	return []string{"zapiks.fr", "www.zapiks.fr", "zapiks.com", "www.zapiks.com"}
}

var (
	reZapiksSlug = regexp.MustCompile(`/([A-Za-z0-9_-]+)\.html$`)
	reZapiksOG   = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:title["'][^>]+content=["']([^"']+)["']`)
	reZapiksSrc  = regexp.MustCompile(`https?://[^"'\s<>]+\.(?:mp4|m3u8)(?:\?[^"'\s<>]*)?`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reZapiksSlug.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "zapiks"
	if m := reZapiksSlug.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	body, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Zapiks: %w", err)
	}
	return ParsePage(body, id, u.String())
}

// ParsePage разбирает HTML-страницу экстремального видео Zapiks.
func ParsePage(body, id, pageURL string) (*model.VideoInfo, error) {
	src := reZapiksSrc.FindString(body)
	if src == "" {
		return nil, fmt.Errorf("поток Zapiks %s не найден", id)
	}
	ext, proto := "mp4", "https"
	if strings.Contains(src, ".m3u8") {
		ext, proto = "m3u8", "m3u8_native"
	}
	title := "Zapiks " + id
	if m := reZapiksOG.FindStringSubmatch(body); m != nil && strings.TrimSpace(m[1]) != "" {
		title = html.UnescapeString(strings.TrimSpace(m[1]))
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "zapiks",
		Formats: []model.Format{{
			ID:       "zapiks-" + ext,
			URL:      html.UnescapeString(src),
			Ext:      ext,
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}

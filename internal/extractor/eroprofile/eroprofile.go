// Package eroprofile — экстрактор EroProfile eroprofile.com (1-to-1 аналог yt_dlp/extractor/eroprofile.py).
package eroprofile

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

func (e *Extractor) Name() string { return "eroprofile" }

func (e *Extractor) Domains() []string {
	return []string{"eroprofile.com", "www.eroprofile.com"}
}

var (
	reEroProfileID  = regexp.MustCompile(`/m/videos/view/([A-Za-z0-9_-]+)`)
	reEroProfileOG  = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:title["'][^>]+content=["']([^"']+)["']`)
	reEroProfileSrc = regexp.MustCompile(`https?://[^"'\s<>]+\.(?:mp4|m4v|m3u8)(?:\?[^"'\s<>]*)?`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reEroProfileID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "eroprofile"
	if m := reEroProfileID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	body, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("EroProfile: %w", err)
	}
	return ParsePage(body, id, u.String())
}

// ParsePage разбирает HTML-страницу EroProfile и извлекает видеопоток.
func ParsePage(body, id, pageURL string) (*model.VideoInfo, error) {
	src := reEroProfileSrc.FindString(body)
	if src == "" {
		return nil, fmt.Errorf("поток EroProfile %s не найден", id)
	}
	ext, proto := "mp4", "https"
	if strings.Contains(src, ".m3u8") {
		ext, proto = "m3u8", "m3u8_native"
	}
	title := "EroProfile " + id
	if m := reEroProfileOG.FindStringSubmatch(body); m != nil && strings.TrimSpace(m[1]) != "" {
		title = html.UnescapeString(strings.TrimSpace(m[1]))
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		AgeLimit:   18,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "eroprofile",
		Formats: []model.Format{{
			ID:       "eroprofile-" + ext,
			URL:      html.UnescapeString(src),
			Ext:      ext,
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}

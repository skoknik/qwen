// Package toypics — экстрактор Toypics videos.toypics.net (1-to-1 аналог yt_dlp/extractor/toypics.py).
package toypics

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

func (e *Extractor) Name() string { return "toypics" }

func (e *Extractor) Domains() []string {
	return []string{"videos.toypics.net", "toypics.net"}
}

var (
	reToypicsID  = regexp.MustCompile(`/view/(\d+)`)
	reToypicsOG  = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:title["'][^>]+content=["']([^"']+)["']`)
	reToypicsSrc = regexp.MustCompile(`https?://[^"'\s<>]+\.(?:mp4|m3u8)(?:\?[^"'\s<>]*)?`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reToypicsID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "toypics"
	if m := reToypicsID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	body, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Toypics: %w", err)
	}
	return ParsePage(body, id, u.String())
}

// ParsePage извлекает метаданные и поток со страницы Toypics.
func ParsePage(body, id, pageURL string) (*model.VideoInfo, error) {
	src := reToypicsSrc.FindString(body)
	if src == "" {
		return nil, fmt.Errorf("поток Toypics %s не найден", id)
	}
	ext, proto := "mp4", "https"
	if strings.Contains(src, ".m3u8") {
		ext, proto = "m3u8", "m3u8_native"
	}
	title := "Toypics " + id
	if m := reToypicsOG.FindStringSubmatch(body); m != nil && strings.TrimSpace(m[1]) != "" {
		title = html.UnescapeString(strings.TrimSpace(m[1]))
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "toypics",
		Formats: []model.Format{{
			ID:       "toypics-" + ext,
			URL:      html.UnescapeString(src),
			Ext:      ext,
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}

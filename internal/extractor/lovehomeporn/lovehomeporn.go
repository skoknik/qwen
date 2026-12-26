// Package lovehomeporn — экстрактор LoveHomePorn lovehomeporn.com (1-to-1 аналог yt_dlp/extractor/lovehomeporn.py).
package lovehomeporn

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

func (e *Extractor) Name() string { return "lovehomeporn" }

func (e *Extractor) Domains() []string {
	return []string{"lovehomeporn.com", "www.lovehomeporn.com"}
}

var (
	reLHPID  = regexp.MustCompile(`/video/(\d+)`)
	reLHPOG  = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:title["'][^>]+content=["']([^"']+)["']`)
	reLHPSrc = regexp.MustCompile(`https?://[^"'\s<>]+\.(?:mp4|m3u8)(?:\?[^"'\s<>]*)?`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reLHPID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "lovehomeporn"
	if m := reLHPID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	body, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("LoveHomePorn: %w", err)
	}
	return ParsePage(body, id, u.String())
}

// ParsePage извлекает метаданные и поток со страницы LoveHomePorn.
func ParsePage(body, id, pageURL string) (*model.VideoInfo, error) {
	src := reLHPSrc.FindString(body)
	if src == "" {
		return nil, fmt.Errorf("поток LoveHomePorn %s не найден", id)
	}
	ext, proto := "mp4", "https"
	if strings.Contains(src, ".m3u8") {
		ext, proto = "m3u8", "m3u8_native"
	}
	title := "LoveHomePorn " + id
	if m := reLHPOG.FindStringSubmatch(body); m != nil && strings.TrimSpace(m[1]) != "" {
		title = html.UnescapeString(strings.TrimSpace(m[1]))
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		AgeLimit:   18,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "lovehomeporn",
		Formats: []model.Format{{
			ID:       "lovehomeporn-" + ext,
			URL:      html.UnescapeString(src),
			Ext:      ext,
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}

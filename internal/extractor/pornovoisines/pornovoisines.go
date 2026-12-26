// Package pornovoisines — экстрактор PornoVoisines pornovoisines.com (1-to-1 аналог yt_dlp/extractor/pornovoisines.py).
package pornovoisines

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

func (e *Extractor) Name() string { return "pornovoisines" }

func (e *Extractor) Domains() []string {
	return []string{"pornovoisines.com", "www.pornovoisines.com"}
}

var (
	rePVID  = regexp.MustCompile(`/video/(\d+)`)
	rePVOG  = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:title["'][^>]+content=["']([^"']+)["']`)
	rePVSrc = regexp.MustCompile(`https?://[^"'\s<>]+\.(?:mp4|m3u8)(?:\?[^"'\s<>]*)?`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePVID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "pornovoisines"
	if m := rePVID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	body, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("PornoVoisines: %w", err)
	}
	return ParsePage(body, id, u.String())
}

// ParsePage разбирает HTML-страницу PornoVoisines и извлекает видеопоток.
func ParsePage(body, id, pageURL string) (*model.VideoInfo, error) {
	src := rePVSrc.FindString(body)
	if src == "" {
		return nil, fmt.Errorf("поток PornoVoisines %s не найден", id)
	}
	ext, proto := "mp4", "https"
	if strings.Contains(src, ".m3u8") {
		ext, proto = "m3u8", "m3u8_native"
	}
	title := "PornoVoisines " + id
	if m := rePVOG.FindStringSubmatch(body); m != nil && strings.TrimSpace(m[1]) != "" {
		title = html.UnescapeString(strings.TrimSpace(m[1]))
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		AgeLimit:   18,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "pornovoisines",
		Formats: []model.Format{{
			ID:       "pornovoisines-" + ext,
			URL:      html.UnescapeString(src),
			Ext:      ext,
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}

// Package projectveritas — экстрактор Project Veritas projectveritas.com (1-to-1 аналог yt_dlp/extractor/projectveritas.py).
package projectveritas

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

func (e *Extractor) Name() string { return "projectveritas" }

func (e *Extractor) Domains() []string {
	return []string{"projectveritas.com", "www.projectveritas.com"}
}

var (
	rePVSlug = regexp.MustCompile(`/(?:news|video)/([A-Za-z0-9_-]+)`)
	rePVOG   = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:title["'][^>]+content=["']([^"']+)["']`)
	rePVMux  = regexp.MustCompile(`https?://stream\.mux\.com/[A-Za-z0-9_-]+\.m3u8`)
	rePVM3U8 = regexp.MustCompile(`https?://[^"'\s<>]+\.m3u8(?:\?[^"'\s<>]*)?`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePVSlug.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "projectveritas"
	if m := rePVSlug.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	body, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("ProjectVeritas: %w", err)
	}
	return ParsePage(body, id, u.String())
}

// ParsePage извлекает Mux/HLS поток со страницы Project Veritas.
func ParsePage(body, id, pageURL string) (*model.VideoInfo, error) {
	stream := rePVMux.FindString(body)
	if stream == "" {
		stream = rePVM3U8.FindString(body)
	}
	if stream == "" {
		return nil, fmt.Errorf("поток ProjectVeritas %s не найден", id)
	}
	title := "ProjectVeritas " + id
	if m := rePVOG.FindStringSubmatch(body); m != nil && strings.TrimSpace(m[1]) != "" {
		title = html.UnescapeString(strings.TrimSpace(m[1]))
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "projectveritas",
		Formats: []model.Format{{
			ID:       "projectveritas-hls",
			URL:      html.UnescapeString(stream),
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

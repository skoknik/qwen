// Package myvidster — экстрактор MyVidster myvidster.com (1-to-1 аналог yt_dlp/extractor/myvidster.py).
package myvidster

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

func (e *Extractor) Name() string { return "myvidster" }

func (e *Extractor) Domains() []string {
	return []string{"myvidster.com", "www.myvidster.com"}
}

var (
	reMyVidsterID  = regexp.MustCompile(`/video/(\d+)`)
	reMyVidsterOG  = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:title["'][^>]+content=["']([^"']+)["']`)
	reMyVidsterSrc = regexp.MustCompile(`(?i)(?:<source[^>]+src=|video_url["']?\s*[:=]\s*)["'](https?://[^"']+\.(?:mp4|m3u8)[^"']*)["']`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMyVidsterID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "myvidster"
	if m := reMyVidsterID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	body, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("MyVidster: %w", err)
	}
	return ParsePage(body, id, u.String())
}

// ParsePage извлекает метаданные и поток MyVidster из HTML.
func ParsePage(body, id, pageURL string) (*model.VideoInfo, error) {
	m := reMyVidsterSrc.FindStringSubmatch(body)
	if m == nil {
		return nil, fmt.Errorf("потоки MyVidster %s не найдены", id)
	}
	src := html.UnescapeString(m[1])
	ext, proto := "mp4", "https"
	if strings.Contains(src, ".m3u8") {
		ext, proto = "m3u8", "m3u8_native"
	}
	title := "MyVidster " + id
	if tm := reMyVidsterOG.FindStringSubmatch(body); tm != nil && strings.TrimSpace(tm[1]) != "" {
		title = html.UnescapeString(strings.TrimSpace(tm[1]))
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "myvidster",
		Formats: []model.Format{{
			ID:       "myvidster-main",
			URL:      src,
			Ext:      ext,
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}

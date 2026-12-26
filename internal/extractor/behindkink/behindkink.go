// Package behindkink — экстрактор BehindKink behindkink.com (1-to-1 аналог yt_dlp/extractor/behindkink.py).
package behindkink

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

func (e *Extractor) Name() string { return "behindkink" }

func (e *Extractor) Domains() []string {
	return []string{"behindkink.com", "www.behindkink.com"}
}

var (
	reBKPath = regexp.MustCompile(`/\d{4}/\d{2}/\d{2}/([A-Za-z0-9_-]+)`)
	reBKOG   = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:title["'][^>]+content=["']([^"']+)["']`)
	reBKSrc  = regexp.MustCompile(`https?://[^"'\s<>]+\.(?:mp4|m3u8)(?:\?[^"'\s<>]*)?`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBKPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "behindkink"
	if m := reBKPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	body, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("BehindKink: %w", err)
	}
	return ParsePage(body, id, u.String())
}

// ParsePage разбирает HTML-страницу BehindKink и извлекает видеопоток.
func ParsePage(body, id, pageURL string) (*model.VideoInfo, error) {
	src := reBKSrc.FindString(body)
	if src == "" {
		return nil, fmt.Errorf("поток BehindKink %s не найден", id)
	}
	ext, proto := "mp4", "https"
	if strings.Contains(src, ".m3u8") {
		ext, proto = "m3u8", "m3u8_native"
	}
	title := "BehindKink " + id
	if m := reBKOG.FindStringSubmatch(body); m != nil && strings.TrimSpace(m[1]) != "" {
		title = html.UnescapeString(strings.TrimSpace(m[1]))
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		AgeLimit:   18,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "behindkink",
		Formats: []model.Format{{
			ID:       "behindkink-" + ext,
			URL:      html.UnescapeString(src),
			Ext:      ext,
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}

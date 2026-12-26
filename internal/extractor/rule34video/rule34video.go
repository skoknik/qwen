// Package rule34video — экстрактор Rule34Video rule34video.com (1-to-1 аналог yt_dlp/extractor/rule34video.py).
package rule34video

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

func (e *Extractor) Name() string { return "rule34video" }

func (e *Extractor) Domains() []string {
	return []string{"rule34video.com", "www.rule34video.com"}
}

var (
	reR34ID  = regexp.MustCompile(`/(?:video|videos)/(\d+)`)
	reR34OG  = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:title["'][^>]+content=["']([^"']+)["']`)
	reR34Src = regexp.MustCompile(`https?://[^"'\s<>]+\.(?:mp4|m3u8)(?:\?[^"'\s<>]*)?`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reR34ID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "rule34video"
	if m := reR34ID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	body, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Rule34Video: %w", err)
	}
	return ParsePage(body, id, u.String())
}

// ParsePage разбирает HTML-страницу Rule34Video и извлекает видеопоток.
func ParsePage(body, id, pageURL string) (*model.VideoInfo, error) {
	src := reR34Src.FindString(body)
	if src == "" {
		return nil, fmt.Errorf("поток Rule34Video %s не найден", id)
	}
	ext, proto := "mp4", "https"
	if strings.Contains(src, ".m3u8") {
		ext, proto = "m3u8", "m3u8_native"
	}
	title := "Rule34Video " + id
	if m := reR34OG.FindStringSubmatch(body); m != nil && strings.TrimSpace(m[1]) != "" {
		title = html.UnescapeString(strings.TrimSpace(m[1]))
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		AgeLimit:   18,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "rule34video",
		Formats: []model.Format{{
			ID:       "rule34video-" + ext,
			URL:      html.UnescapeString(src),
			Ext:      ext,
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

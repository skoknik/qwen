// Package softwhiteunderbelly — экстрактор Soft White Underbelly (1-to-1 аналог yt_dlp/extractor/softwhiteunderbelly.py).
package softwhiteunderbelly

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

func (e *Extractor) Name() string { return "softwhiteunderbelly" }

func (e *Extractor) Domains() []string {
	return []string{"softwhiteunderbelly.com", "www.softwhiteunderbelly.com"}
}

var (
	reSWUSlug = regexp.MustCompile(`/videos/([A-Za-z0-9_-]+)`)
	reSWUOG   = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:title["'][^>]+content=["']([^"']+)["']`)
	reSWUM3U8 = regexp.MustCompile(`https?://[^"'\s<>]+\.m3u8(?:\?[^"'\s<>]*)?`)
	reSWUMP4  = regexp.MustCompile(`https?://[^"'\s<>]+\.mp4(?:\?[^"'\s<>]*)?`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSWUSlug.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "softwhiteunderbelly"
	if m := reSWUSlug.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	body, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("SoftWhiteUnderbelly: %w", err)
	}
	return ParsePage(body, id, u.String())
}

// ParsePage разбирает страницу интервью Soft White Underbelly.
func ParsePage(body, id, pageURL string) (*model.VideoInfo, error) {
	var formats []model.Format
	if m := reSWUM3U8.FindString(body); m != "" {
		formats = append(formats, model.Format{
			ID:       "swu-hls",
			URL:      html.UnescapeString(m),
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if m := reSWUMP4.FindString(body); m != "" {
		formats = append(formats, model.Format{
			ID:       "swu-mp4",
			URL:      html.UnescapeString(m),
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки SoftWhiteUnderbelly %s не найдены", id)
	}
	title := "SoftWhiteUnderbelly " + id
	if m := reSWUOG.FindStringSubmatch(body); m != nil && strings.TrimSpace(m[1]) != "" {
		title = html.UnescapeString(strings.TrimSpace(m[1]))
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "softwhiteunderbelly",
		Formats:    formats,
	}, nil
}

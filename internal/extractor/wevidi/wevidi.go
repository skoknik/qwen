// Package wevidi — экстрактор WeVidi wevidi.net (1-to-1 аналог yt_dlp/extractor/wevidi.py).
package wevidi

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

func (e *Extractor) Name() string { return "wevidi" }

func (e *Extractor) Domains() []string {
	return []string{"wevidi.net", "www.wevidi.net"}
}

var (
	reWeVidiID   = regexp.MustCompile(`/(?:v|video)/([A-Za-z0-9_-]+)`)
	reWeVidiOG   = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:title["'][^>]+content=["']([^"']+)["']`)
	reWeVidiM3U8 = regexp.MustCompile(`https?://[^"'\s<>]+\.m3u8(?:\?[^"'\s<>]*)?`)
	reWeVidiMP4  = regexp.MustCompile(`https?://[^"'\s<>]+\.mp4(?:\?[^"'\s<>]*)?`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reWeVidiID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "wevidi"
	if m := reWeVidiID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	body, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("WeVidi: %w", err)
	}
	return ParsePage(body, id, u.String())
}

// ParsePage разбирает HTML-страницу видеоролика WeVidi.
func ParsePage(body, id, pageURL string) (*model.VideoInfo, error) {
	var formats []model.Format
	if m := reWeVidiM3U8.FindString(body); m != "" {
		formats = append(formats, model.Format{
			ID:       "wevidi-hls",
			URL:      html.UnescapeString(m),
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if m := reWeVidiMP4.FindString(body); m != "" {
		formats = append(formats, model.Format{
			ID:       "wevidi-mp4",
			URL:      html.UnescapeString(m),
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки WeVidi %s не найдены", id)
	}
	title := "WeVidi " + id
	if m := reWeVidiOG.FindStringSubmatch(body); m != nil && strings.TrimSpace(m[1]) != "" {
		title = html.UnescapeString(strings.TrimSpace(m[1]))
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "wevidi",
		Formats:    formats,
	}, nil
}

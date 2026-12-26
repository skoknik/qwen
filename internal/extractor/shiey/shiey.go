// Package shiey — экстрактор Shiey shiey.com (1-to-1 аналог yt_dlp/extractor/shiey.py).
package shiey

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

func (e *Extractor) Name() string { return "shiey" }

func (e *Extractor) Domains() []string {
	return []string{"shiey.com", "www.shiey.com"}
}

var (
	reShieySlug = regexp.MustCompile(`/videos/v/([A-Za-z0-9_-]+)`)
	reShieyOG   = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:title["'][^>]+content=["']([^"']+)["']`)
	reShieyM3U8 = regexp.MustCompile(`https?://[^"'\s<>]+\.m3u8(?:\?[^"'\s<>]*)?`)
	reShieyMP4  = regexp.MustCompile(`https?://[^"'\s<>]+\.mp4(?:\?[^"'\s<>]*)?`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reShieySlug.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "shiey"
	if m := reShieySlug.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	body, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Shiey: %w", err)
	}
	return ParsePage(body, id, u.String())
}

// ParsePage извлекает видеопотоки со страницы Shiey.
func ParsePage(body, id, pageURL string) (*model.VideoInfo, error) {
	var formats []model.Format
	if m := reShieyM3U8.FindString(body); m != "" {
		formats = append(formats, model.Format{
			ID:       "shiey-hls",
			URL:      html.UnescapeString(m),
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if m := reShieyMP4.FindString(body); m != "" {
		formats = append(formats, model.Format{
			ID:       "shiey-mp4",
			URL:      html.UnescapeString(m),
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Shiey %s не найдены", id)
	}
	title := "Shiey " + id
	if m := reShieyOG.FindStringSubmatch(body); m != nil && strings.TrimSpace(m[1]) != "" {
		title = html.UnescapeString(strings.TrimSpace(m[1]))
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   "shiey",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "shiey",
		Formats:    formats,
	}, nil
}

// Package webcamerapl — экстрактор WebCamera.pl webcamera.pl (1-to-1 аналог yt_dlp/extractor/webcamerapl.py).
package webcamerapl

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

func (e *Extractor) Name() string { return "webcamerapl" }

func (e *Extractor) Domains() []string {
	return []string{"webcamera.pl", "www.webcamera.pl"}
}

var (
	reWebCamSlug = regexp.MustCompile(`/kamera/([A-Za-z0-9_-]+)`)
	reWebCamOG   = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:title["'][^>]+content=["']([^"']+)["']`)
	reWebCamM3U8 = regexp.MustCompile(`https?://[^"'\s<>]+\.m3u8(?:\?[^"'\s<>]*)?`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reWebCamSlug.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "webcamerapl"
	if m := reWebCamSlug.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	body, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("WebCameraPL: %w", err)
	}
	return ParsePage(body, id, u.String())
}

// ParsePage извлекает живой HLS-поток камеры WebCamera.pl.
func ParsePage(body, id, pageURL string) (*model.VideoInfo, error) {
	m3u8 := reWebCamM3U8.FindString(body)
	if m3u8 == "" {
		return nil, fmt.Errorf("HLS-поток WebCameraPL %s не найден", id)
	}
	title := "WebCamera.pl " + id
	if m := reWebCamOG.FindStringSubmatch(body); m != nil && strings.TrimSpace(m[1]) != "" {
		title = html.UnescapeString(strings.TrimSpace(m[1]))
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		IsLive:     true,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "webcamerapl",
		Formats: []model.Format{{
			ID:       "webcamerapl-hls",
			URL:      html.UnescapeString(m3u8),
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: false,
			Quality:  10720,
		}},
	}, nil
}

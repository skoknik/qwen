// Package caltrans — экстрактор дорожных камер Caltrans cwwp2.dot.ca.gov (1-to-1 аналог yt_dlp/extractor/caltrans.py).
package caltrans

import (
	"context"
	"fmt"
	"net/url"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "caltrans" }

func (e *Extractor) Domains() []string {
	return []string{"cwwp2.dot.ca.gov", "video.dot.ca.gov"}
}

var (
	reCaltransPath = regexp.MustCompile(`/vm/loc/d\d+/([a-z0-9_-]+)\.htm`)
	reM3U8         = regexp.MustCompile(`["'](https?://[^"']+\.m3u8[^"']*)["']`)
	reTitle        = regexp.MustCompile(`<title>([^<]+)</title>`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCaltransPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "caltrans"
	if m := reCaltransPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	raw, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Caltrans: %w", err)
	}
	return ParseCameraHTML(raw, id, u.String())
}

// ParseCameraHTML извлекает HLS-поток дорожной камеры Caltrans.
func ParseCameraHTML(html, id, pageURL string) (*model.VideoInfo, error) {
	m := reM3U8.FindStringSubmatch(html)
	if m == nil {
		return nil, fmt.Errorf("HLS-поток Caltrans %s не найден", id)
	}
	title := "Caltrans " + id
	if tm := reTitle.FindStringSubmatch(html); tm != nil && tm[1] != "" {
		title = tm[1]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		IsLive:     true,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "caltrans",
		Formats: []model.Format{{
			ID:       "caltrans-hls",
			URL:      m[1],
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: false,
			Quality:  10720,
		}},
	}, nil
}

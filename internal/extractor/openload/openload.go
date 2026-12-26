// Package openload — экстрактор Openload openload.co (1-to-1 аналог yt_dlp/extractor/openload.py).
package openload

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

func (e *Extractor) Name() string { return "openload" }

func (e *Extractor) Domains() []string {
	return []string{"openload.co", "oload.tv", "openload.io"}
}

var (
	reOpenloadID  = regexp.MustCompile(`/(?:f|embed)/([A-Za-z0-9_-]{8,})`)
	reOpenloadOG  = regexp.MustCompile(`(?i)<meta[^>]+name=["']og:title["'][^>]+content=["']([^"']+)["']`)
	reOpenloadSrc = regexp.MustCompile(`https?://[^"'\s<>]+/(?:stream|dl)/[^"'\s<>]+`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reOpenloadID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "openload"
	if m := reOpenloadID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	body, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Openload: %w", err)
	}
	return ParsePage(body, id, u.String())
}

// ParsePage извлекает метаданные и ссылку на поток со страницы Openload.
func ParsePage(body, id, pageURL string) (*model.VideoInfo, error) {
	src := reOpenloadSrc.FindString(body)
	if src == "" {
		return nil, fmt.Errorf("поток Openload %s не найден", id)
	}
	title := "Openload " + id
	if m := reOpenloadOG.FindStringSubmatch(body); m != nil && strings.TrimSpace(m[1]) != "" {
		title = html.UnescapeString(strings.TrimSpace(m[1]))
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "openload",
		Formats: []model.Format{{
			ID:       "openload-mp4",
			URL:      html.UnescapeString(src),
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}

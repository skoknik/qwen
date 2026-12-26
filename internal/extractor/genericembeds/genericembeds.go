// Package genericembeds — экстрактор встроенных HTML5/iframe плееров (1-to-1 аналог yt_dlp/extractor/genericembeds.py).
package genericembeds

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

func (e *Extractor) Name() string { return "genericembeds" }

func (e *Extractor) Domains() []string {
	return []string{"embed.html5player.local"}
}

var (
	reEmbedPath  = regexp.MustCompile(`/embed/([a-zA-Z0-9_-]+)`)
	reIframeSrc  = regexp.MustCompile(`<iframe[^>]+src=["'](https?://[^"']+)["']`)
	reSourceMedia = regexp.MustCompile(`https?://[^"'\s]+\.(?:m3u8|mpd|mp4)`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reEmbedPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "embed"
	if m := reEmbedPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	html, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("GenericEmbeds: %w", err)
	}
	return ParseEmbedHTML(html, id, u.String())
}

// ParseEmbedHTML извлекает встроенный iframe или прямой медиапоток из HTML.
func ParseEmbedHTML(html, id, pageURL string) (*model.VideoInfo, error) {
	var mediaURL string
	if m := reSourceMedia.FindString(html); m != "" {
		mediaURL = m
	} else if m := reIframeSrc.FindStringSubmatch(html); m != nil {
		mediaURL = m[1]
	}
	if mediaURL == "" {
		return nil, fmt.Errorf("встроенный плеер %s не найден", id)
	}
	ext := "mp4"
	proto := "https"
	if regexp.MustCompile(`\.m3u8`).MatchString(mediaURL) {
		ext = "m3u8"
		proto = "m3u8_native"
	} else if regexp.MustCompile(`\.mpd`).MatchString(mediaURL) {
		ext = "mpd"
		proto = "http_dash_segments"
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      "Embedded Video " + id,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "genericembeds",
		Formats: []model.Format{{
			ID:       "embed-" + ext,
			URL:      mediaURL,
			Ext:      ext,
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

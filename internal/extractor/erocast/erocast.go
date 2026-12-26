// Package erocast — экстрактор Erocast erocast.me (1-to-1 аналог yt_dlp/extractor/erocast.py).
package erocast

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

func (e *Extractor) Name() string { return "erocast" }

func (e *Extractor) Domains() []string {
	return []string{"erocast.me", "www.erocast.me"}
}

var (
	reErocastID    = regexp.MustCompile(`/track/(\d+)`)
	reErocastOG    = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:title["'][^>]+content=["']([^"']+)["']`)
	reErocastAudio = regexp.MustCompile(`https?://[^"'\s<>]+\.(?:mp3|m4a|ogg)(?:\?[^"'\s<>]*)?`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reErocastID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "erocast"
	if m := reErocastID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	body, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Erocast: %w", err)
	}
	return ParsePage(body, id, u.String())
}

// ParsePage извлекает аудиотрек со страницы Erocast.
func ParsePage(body, id, pageURL string) (*model.VideoInfo, error) {
	src := reErocastAudio.FindString(body)
	if src == "" {
		return nil, fmt.Errorf("аудиофайл Erocast %s не найден", id)
	}
	ext := "mp3"
	if strings.Contains(src, ".m4a") {
		ext = "m4a"
	} else if strings.Contains(src, ".ogg") {
		ext = "ogg"
	}
	title := "Erocast " + id
	if m := reErocastOG.FindStringSubmatch(body); m != nil && strings.TrimSpace(m[1]) != "" {
		title = html.UnescapeString(strings.TrimSpace(m[1]))
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "erocast",
		Formats: []model.Format{{
			ID:       "erocast-" + ext,
			URL:      html.UnescapeString(src),
			Ext:      ext,
			Protocol: "https",
			HasAudio: true,
			Quality:  192,
		}},
	}, nil
}

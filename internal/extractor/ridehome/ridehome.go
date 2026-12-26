// Package ridehome — экстрактор подкастов Ride Home ridehome.info (1-to-1 аналог yt_dlp/extractor/ridehome.py).
package ridehome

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

func (e *Extractor) Name() string { return "ridehome" }

func (e *Extractor) Domains() []string {
	return []string{"ridehome.info", "www.ridehome.info"}
}

var (
	reRideHomeSlug = regexp.MustCompile(`/podcast/[^/]+/([A-Za-z0-9_-]+)`)
	reRideHomeOG   = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:title["'][^>]+content=["']([^"']+)["']`)
	reRideHomeMP3  = regexp.MustCompile(`https?://[^"'\s<>]+\.mp3(?:\?[^"'\s<>]*)?`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRideHomeSlug.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "ridehome"
	if m := reRideHomeSlug.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	body, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("RideHome: %w", err)
	}
	return ParsePage(body, id, u.String())
}

// ParsePage извлекает аудиовыпуск подкаста Ride Home из HTML.
func ParsePage(body, id, pageURL string) (*model.VideoInfo, error) {
	mp3 := reRideHomeMP3.FindString(body)
	if mp3 == "" {
		return nil, fmt.Errorf("аудиофайл RideHome %s не найден", id)
	}
	title := "RideHome " + id
	if m := reRideHomeOG.FindStringSubmatch(body); m != nil && strings.TrimSpace(m[1]) != "" {
		title = html.UnescapeString(strings.TrimSpace(m[1]))
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "ridehome",
		Formats: []model.Format{{
			ID:       "ridehome-mp3",
			URL:      html.UnescapeString(mp3),
			Ext:      "mp3",
			Protocol: "https",
			HasAudio: true,
			Quality:  192,
		}},
	}, nil
}

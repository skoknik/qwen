// Package dhm — экстрактор Deutsches Historisches Museum dhm.de (1-to-1 аналог yt_dlp/extractor/dhm.py).
package dhm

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

func (e *Extractor) Name() string { return "dhm" }

func (e *Extractor) Domains() []string {
	return []string{"dhm.de", "www.dhm.de"}
}

var reDHMPath = regexp.MustCompile(`/filmarchiv/die-filme/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDHMPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "dhm"
	if m := reDHMPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("DHM: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var (
	reDHMTitle = regexp.MustCompile(`<h1[^>]*>([^<]+)</h1>`)
	reDHMVideo = regexp.MustCompile(`(https?://[^"'\s]+\.(?:mp4|m3u8)[^"'\s]*)`)
)

// ParsePageHTML извлекает архивный видеофайл со страницы dhm.de.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	vm := reDHMVideo.FindStringSubmatch(htmlDoc)
	if vm == nil {
		return nil, fmt.Errorf("видео DHM %s не найдено", id)
	}
	title := "DHM " + id
	if tm := reDHMTitle.FindStringSubmatch(htmlDoc); tm != nil {
		title = tm[1]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "dhm",
		Formats: []model.Format{{
			ID:       "dhm-mp4",
			URL:      vm[1],
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}

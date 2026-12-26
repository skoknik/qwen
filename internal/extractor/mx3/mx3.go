// Package mx3 — экстрактор Mx3 (Швейцарская музыкальная платформа SRG SSR) mx3.ch (1-to-1 аналог yt_dlp/extractor/mx3.py).
package mx3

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

func (e *Extractor) Name() string { return "mx3" }

func (e *Extractor) Domains() []string {
	return []string{"mx3.ch", "www.mx3.ch"}
}

var reMx3Path = regexp.MustCompile(`/t/([a-zA-Z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMx3Path.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "mx3"
	if m := reMx3Path.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Mx3: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var (
	reMx3Title  = regexp.MustCompile(`<meta[^>]+property="og:title"[^>]+content="([^"]+)"`)
	reMx3Thumb  = regexp.MustCompile(`<meta[^>]+property="og:image"[^>]+content="([^"]+)"`)
	reMx3Stream = regexp.MustCompile(`data-audio-url="(https?://[^"]+\.(?:mp3|m4a)[^"]*)"`)
)

// ParsePageHTML извлекает аудиотрек со страницы mx3.ch.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	sm := reMx3Stream.FindStringSubmatch(htmlDoc)
	if sm == nil {
		return nil, fmt.Errorf("аудиопоток Mx3 %s не найден", id)
	}
	title := "Mx3 " + id
	if tm := reMx3Title.FindStringSubmatch(htmlDoc); tm != nil {
		title = tm[1]
	}
	thumb := ""
	if im := reMx3Thumb.FindStringSubmatch(htmlDoc); im != nil {
		thumb = im[1]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Thumbnail:  thumb,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "mx3",
		Formats: []model.Format{{
			ID:       "mx3-mp3",
			URL:      sm[1],
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  320,
		}},
	}, nil
}

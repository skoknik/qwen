// Package tv24ua — экстрактор 24tv.ua (24 Канал) (1-to-1 аналог yt_dlp/extractor/tv24ua.py).
package tv24ua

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

func (e *Extractor) Name() string { return "tv24ua" }

func (e *Extractor) Domains() []string {
	return []string{"24tv.ua", "www.24tv.ua"}
}

var reTV24UAPath = regexp.MustCompile(`_n(\d+)$`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTV24UAPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "tv24ua"
	if m := reTV24UAPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("24tv.ua: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var (
	reTV24Title  = regexp.MustCompile(`<meta[^>]+property="og:title"[^>]+content="([^"]+)"`)
	reTV24Thumb  = regexp.MustCompile(`<meta[^>]+property="og:image"[^>]+content="([^"]+)"`)
	reTV24Stream = regexp.MustCompile(`(https?://[^"'\s]+\.(?:mp4|m3u8)[^"'\s]*)`)
)

// ParsePageHTML извлекает встроенное видео со страницы новости 24tv.ua.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	sm := reTV24Stream.FindStringSubmatch(htmlDoc)
	if sm == nil {
		return nil, fmt.Errorf("видео 24tv.ua %s не найдено", id)
	}
	title := "24tv.ua " + id
	if tm := reTV24Title.FindStringSubmatch(htmlDoc); tm != nil {
		title = tm[1]
	}
	thumb := ""
	if im := reTV24Thumb.FindStringSubmatch(htmlDoc); im != nil {
		thumb = im[1]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Thumbnail:  thumb,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "tv24ua",
		Formats: []model.Format{{
			ID:       "tv24ua-mp4",
			URL:      sm[1],
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}

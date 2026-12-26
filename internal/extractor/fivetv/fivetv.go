// Package fivetv — экстрактор 5TV / Пятый канал 5-tv.ru (1-to-1 аналог yt_dlp/extractor/fivetv.py).
package fivetv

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

func (e *Extractor) Name() string { return "fivetv" }

func (e *Extractor) Domains() []string {
	return []string{"5-tv.ru", "www.5-tv.ru"}
}

var reFiveTVPath = regexp.MustCompile(`/(?:news|video|programs|films)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reFiveTVPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "fivetv"
	if m := reFiveTVPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("5-tv: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var (
	reFiveTitle  = regexp.MustCompile(`<meta[^>]+property="og:title"[^>]+content="([^"]+)"`)
	reFiveThumb  = regexp.MustCompile(`<meta[^>]+property="og:image"[^>]+content="([^"]+)"`)
	reFiveStream = regexp.MustCompile(`(https?://[^"'\s]+\.(?:mp4|m3u8)[^"'\s]*)`)
)

// ParsePageHTML извлекает видеопоток со страницы 5-tv.ru.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	sm := reFiveStream.FindStringSubmatch(htmlDoc)
	if sm == nil {
		return nil, fmt.Errorf("видеопоток 5-tv %s не найден", id)
	}
	title := "5-tv " + id
	if tm := reFiveTitle.FindStringSubmatch(htmlDoc); tm != nil {
		title = tm[1]
	}
	thumb := ""
	if im := reFiveThumb.FindStringSubmatch(htmlDoc); im != nil {
		thumb = im[1]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Thumbnail:  thumb,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "fivetv",
		Formats: []model.Format{{
			ID:       "fivetv-mp4",
			URL:      sm[1],
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}

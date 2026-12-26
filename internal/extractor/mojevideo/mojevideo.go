// Package mojevideo — экстрактор Mojevideo (Словакия) mojevideo.sk (1-to-1 аналог yt_dlp/extractor/mojevideo.py).
package mojevideo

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

func (e *Extractor) Name() string { return "mojevideo" }

func (e *Extractor) Domains() []string {
	return []string{"mojevideo.sk", "www.mojevideo.sk"}
}

var reMojevideoPath = regexp.MustCompile(`/video/([a-zA-Z0-9]+)/([a-zA-Z0-9_-]+)\.html`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMojevideoPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "mojevideo"
	if m := reMojevideoPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Mojevideo: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var (
	reMVTitle  = regexp.MustCompile(`<meta[^>]+property="og:title"[^>]+content="([^"]+)"`)
	reMVThumb  = regexp.MustCompile(`<meta[^>]+property="og:image"[^>]+content="([^"]+)"`)
	reMVStream = regexp.MustCompile(`(https?://[^"'\s]+\.mp4[^"'\s]*)`)
)

// ParsePageHTML извлекает MP4-поток и метаданные со страницы mojevideo.sk.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	sm := reMVStream.FindStringSubmatch(htmlDoc)
	if sm == nil {
		return nil, fmt.Errorf("видеопоток Mojevideo %s не найден", id)
	}
	title := "Mojevideo " + id
	if tm := reMVTitle.FindStringSubmatch(htmlDoc); tm != nil {
		title = tm[1]
	}
	thumb := ""
	if im := reMVThumb.FindStringSubmatch(htmlDoc); im != nil {
		thumb = im[1]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Thumbnail:  thumb,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "mojevideo",
		Formats: []model.Format{{
			ID:       "mojevideo-mp4",
			URL:      sm[1],
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}

// Package cgtn — экстрактор CGTN news.cgtn.com (1-to-1 аналог yt_dlp/extractor/cgtn.py).
package cgtn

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

func (e *Extractor) Name() string { return "cgtn" }

func (e *Extractor) Domains() []string {
	return []string{"cgtn.com", "news.cgtn.com", "www.cgtn.com"}
}

var reCGTNID = regexp.MustCompile(`/news/[^/]+/([A-Za-z0-9]+)/index\.html`)
var reCGTNVideo = regexp.MustCompile(`data-video=["'](https?://[^"']+\.(?:m3u8|mp4)[^"']*)["']`)
var reCGTNTitle = regexp.MustCompile(`<meta[^>]+property=["']og:title["'][^>]+content=["']([^"']+)["']`)
var reCGTNThumb = regexp.MustCompile(`<meta[^>]+property=["']og:image["'][^>]+content=["']([^"']+)["']`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCGTNID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reCGTNID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID CGTN из %s", u)
	}
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка CGTN: %w", err)
	}
	return ParseHTML(page, m[1], u.String())
}

// ParseHTML извлекает видеопоток и метаданные со страницы CGTN.
func ParseHTML(html []byte, id, pageURL string) (*model.VideoInfo, error) {
	vm := reCGTNVideo.FindSubmatch(html)
	if vm == nil {
		return nil, fmt.Errorf("видеопоток CGTN %s не найден", id)
	}
	streamURL := string(vm[1])
	title := id
	if tm := reCGTNTitle.FindSubmatch(html); tm != nil {
		title = string(tm[1])
	}
	thumb := ""
	if im := reCGTNThumb.FindSubmatch(html); im != nil {
		thumb = string(im[1])
	}
	proto := "https"
	if regexp.MustCompile(`\.m3u8`).MatchString(streamURL) {
		proto = "m3u8"
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Thumbnail:  thumb,
		Uploader:   "CGTN",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "cgtn",
		Formats: []model.Format{{
			ID:       proto,
			URL:      streamURL,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

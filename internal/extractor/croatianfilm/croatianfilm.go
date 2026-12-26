// Package croatianfilm — экстрактор Croatian Film Database croatian.film (1-to-1 аналог yt_dlp/extractor/croatianfilm.py).
package croatianfilm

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

func (e *Extractor) Name() string { return "croatianfilm" }

func (e *Extractor) Domains() []string {
	return []string{"croatian.film", "www.croatian.film"}
}

var reCroatianFilmPath = regexp.MustCompile(`/(?:en|hr)/films/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCroatianFilmPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "croatianfilm"
	if m := reCroatianFilmPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("CroatianFilm: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var (
	reCFTitle  = regexp.MustCompile(`<meta[^>]+property="og:title"[^>]+content="([^"]+)"`)
	reCFThumb  = regexp.MustCompile(`<meta[^>]+property="og:image"[^>]+content="([^"]+)"`)
	reCFStream = regexp.MustCompile(`(https?://[^"'\s]+\.(?:m3u8|mp4)[^"'\s]*)`)
)

// ParsePageHTML извлекает поток и метаданные со страницы croatian.film.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	sm := reCFStream.FindStringSubmatch(htmlDoc)
	if sm == nil {
		return nil, fmt.Errorf("видеопоток CroatianFilm %s не найден", id)
	}
	title := "Croatian Film " + id
	if tm := reCFTitle.FindStringSubmatch(htmlDoc); tm != nil {
		title = tm[1]
	}
	thumb := ""
	if im := reCFThumb.FindStringSubmatch(htmlDoc); im != nil {
		thumb = im[1]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Thumbnail:  thumb,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "croatianfilm",
		Formats: []model.Format{{
			ID:       "cf-hls",
			URL:      sm[1],
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

// Package liputan6 — экстрактор Liputan6 (Индонезия) liputan6.com (1-to-1 аналог yt_dlp/extractor/liputan6.py).
package liputan6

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

func (e *Extractor) Name() string { return "liputan6" }

func (e *Extractor) Domains() []string {
	return []string{"liputan6.com", "www.liputan6.com"}
}

var reLiputanPath = regexp.MustCompile(`/[^/]+/read/(\d+)/`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reLiputanPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "liputan6"
	if m := reLiputanPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Liputan6: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var (
	reL6Title  = regexp.MustCompile(`<meta[^>]+property="og:title"[^>]+content="([^"]+)"`)
	reL6Thumb  = regexp.MustCompile(`<meta[^>]+property="og:image"[^>]+content="([^"]+)"`)
	reL6Stream = regexp.MustCompile(`(https?://[^"'\s]+\.(?:m3u8|mp4)[^"'\s]*)`)
)

// ParsePageHTML извлекает видеопоток со страницы liputan6.com.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	sm := reL6Stream.FindStringSubmatch(htmlDoc)
	if sm == nil {
		return nil, fmt.Errorf("видеопоток Liputan6 %s не найден", id)
	}
	title := "Liputan6 " + id
	if tm := reL6Title.FindStringSubmatch(htmlDoc); tm != nil {
		title = tm[1]
	}
	thumb := ""
	if im := reL6Thumb.FindStringSubmatch(htmlDoc); im != nil {
		thumb = im[1]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Thumbnail:  thumb,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "liputan6",
		Formats: []model.Format{{
			ID:       "liputan6-hls",
			URL:      sm[1],
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}

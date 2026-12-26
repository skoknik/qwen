// Package folketinget — экстрактор Folketinget (Парламент Дании) ft.dk (1-to-1 аналог yt_dlp/extractor/folketinget.py).
package folketinget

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

func (e *Extractor) Name() string { return "folketinget" }

func (e *Extractor) Domains() []string {
	return []string{"ft.dk", "www.ft.dk"}
}

var reFTPath = regexp.MustCompile(`/aktuelt/webtv/video/\d+/[^/]+/(\d+)\.aspx`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reFTPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "folketinget"
	if m := reFTPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Folketinget: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var (
	reFTTitle  = regexp.MustCompile(`<h1[^>]*>([^<]+)</h1>`)
	reFTStream = regexp.MustCompile(`(https?://[^"'\s]+\.(?:m3u8|mp4)[^"'\s]*)`)
)

// ParsePageHTML извлекает видеопоток заседания со страницы ft.dk.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	sm := reFTStream.FindStringSubmatch(htmlDoc)
	if sm == nil {
		return nil, fmt.Errorf("видеопоток Folketinget %s не найден", id)
	}
	title := "Folketinget " + id
	if tm := reFTTitle.FindStringSubmatch(htmlDoc); tm != nil {
		title = tm[1]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "folketinget",
		Formats: []model.Format{{
			ID:       "ft-hls",
			URL:      sm[1],
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}

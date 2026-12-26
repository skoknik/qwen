// Package manyvids — экстрактор ManyVids (1-to-1 аналог yt_dlp/extractor/manyvids.py).
package manyvids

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

func (e *Extractor) Name() string { return "manyvids" }

func (e *Extractor) Domains() []string {
	return []string{"manyvids.com", "www.manyvids.com"}
}

var reMVID = regexp.MustCompile(`/Video/(\d+)`)
var reMVSrc = regexp.MustCompile(`data-(?:video-filepath|meta-video)=["'](https?://[^"']+\.(?:mp4|m3u8)[^"']*)["']`)
var reMVTitle = regexp.MustCompile(`<meta[^>]+property=["']og:title["'][^>]+content=["']([^"']+)["']`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMVID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reMVID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID ManyVids из %s", u)
	}
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка ManyVids: %w", err)
	}
	return ParseHTML(page, m[1], u.String())
}

// ParseHTML извлекает видеопоток со страницы ManyVids.
func ParseHTML(html []byte, id, pageURL string) (*model.VideoInfo, error) {
	sm := reMVSrc.FindSubmatch(html)
	if sm == nil {
		return nil, fmt.Errorf("видеопоток ManyVids %s не найден", id)
	}
	src := string(sm[1])
	title := id
	if tm := reMVTitle.FindSubmatch(html); tm != nil {
		title = string(tm[1])
	}
	proto := "https"
	if regexp.MustCompile(`\.m3u8`).MatchString(src) {
		proto = "m3u8"
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   "ManyVids",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "manyvids",
		Formats: []model.Format{{
			ID:       proto,
			URL:      src,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

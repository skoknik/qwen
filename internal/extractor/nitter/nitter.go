// Package nitter — экстрактор Nitter (1-to-1 аналог yt_dlp/extractor/nitter.py).
package nitter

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

func (e *Extractor) Name() string { return "nitter" }

func (e *Extractor) Domains() []string {
	return []string{"nitter.net", "nitter.poast.org", "nitter.privacydev.net", "xcancel.com"}
}

var reNitterID = regexp.MustCompile(`/([^/]+)/status/(\d+)`)
var reNitterSrc = regexp.MustCompile(`(?:data-url|src)=["']([^"']*(?:\.m3u8|\.mp4|/video/[^"']+))["']`)
var reNitterTitle = regexp.MustCompile(`<meta[^>]+property=["']og:description["'][^>]+content=["']([^"']+)["']`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNitterID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reNitterID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Nitter из %s", u)
	}
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка Nitter: %w", err)
	}
	return ParseHTML(page, m[2], m[1], u.Scheme+"://"+u.Host, u.String())
}

// ParseHTML извлекает видеопоток со страницы статуса Nitter.
func ParseHTML(html []byte, id, author, baseURL, pageURL string) (*model.VideoInfo, error) {
	sm := reNitterSrc.FindSubmatch(html)
	if sm == nil {
		return nil, fmt.Errorf("видео Nitter %s не найдено", id)
	}
	src := string(sm[1])
	if len(src) > 0 && src[0] == '/' {
		src = baseURL + src
	}
	title := author + " - " + id
	if tm := reNitterTitle.FindSubmatch(html); tm != nil {
		title = string(tm[1])
	}
	proto := "https"
	if regexp.MustCompile(`\.m3u8`).MatchString(src) {
		proto = "m3u8"
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   author,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "nitter",
		Formats: []model.Format{{
			ID:       proto,
			URL:      src,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}

// Package ndtv — экстрактор NDTV ndtv.com (1-to-1 аналог yt_dlp/extractor/ndtv.py).
package ndtv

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

func (e *Extractor) Name() string { return "ndtv" }

func (e *Extractor) Domains() []string {
	return []string{"ndtv.com", "www.ndtv.com", "khabar.ndtv.com", "sports.ndtv.com"}
}

var reNDTVID = regexp.MustCompile(`/video/[^/?#]+-(\d{5,})`)
var reNDTVSrc = regexp.MustCompile(`__filename\s*=\s*['"]([^'"]+\.(?:mp4|m3u8))['"]`)
var reNDTVTitle = regexp.MustCompile(`__title\s*=\s*['"]([^'"]+)['"]`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNDTVID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reNDTVID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID NDTV из %s", u)
	}
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка NDTV: %w", err)
	}
	return ParseHTML(page, m[1], u.String())
}

// ParseHTML извлекает видеопоток со страницы NDTV.
func ParseHTML(html []byte, id, pageURL string) (*model.VideoInfo, error) {
	sm := reNDTVSrc.FindSubmatch(html)
	if sm == nil {
		return nil, fmt.Errorf("файл видео NDTV %s не найден", id)
	}
	src := string(sm[1])
	if !regexp.MustCompile(`^https?://`).MatchString(src) {
		src = "https://bitcast-b.bitgravity.com/ndtvod/23372/ndtv/" + src
	}
	title := id
	if tm := reNDTVTitle.FindSubmatch(html); tm != nil {
		title = string(tm[1])
	}
	proto := "https"
	if regexp.MustCompile(`\.m3u8`).MatchString(src) {
		proto = "m3u8"
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   "NDTV",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "ndtv",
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

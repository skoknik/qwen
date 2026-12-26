// Package xnxx — экстрактор XNXX xnxx.com (1-to-1 аналог yt_dlp/extractor/xnxx.py).
package xnxx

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

func (e *Extractor) Name() string { return "xnxx" }

func (e *Extractor) Domains() []string {
	return []string{"xnxx.com", "www.xnxx.com"}
}

var reXNXXID = regexp.MustCompile(`/video-([a-z0-9]+)/`)
var reXNXXTitle = regexp.MustCompile(`html5player\.setVideoTitle\(['"]([^'"]+)['"]\)`)
var reXNXXHLS = regexp.MustCompile(`html5player\.setVideoHLS\(['"]([^'"]+)['"]\)`)
var reXNXXHigh = regexp.MustCompile(`html5player\.setVideoUrlHigh\(['"]([^'"]+)['"]\)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reXNXXID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reXNXXID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID XNXX из %s", u)
	}
	id := m[1]
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка XNXX: %w", err)
	}
	return ParsePlayerHTML(string(page), id, u.String())
}

// ParsePlayerHTML извлекает потоки html5player из HTML страницы XNXX.
func ParsePlayerHTML(html, id, pageURL string) (*model.VideoInfo, error) {
	title := id
	if m := reXNXXTitle.FindStringSubmatch(html); m != nil {
		title = m[1]
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      title,
		AgeLimit:   18,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "xnxx",
	}
	if m := reXNXXHLS.FindStringSubmatch(html); m != nil {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      m[1],
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if m := reXNXXHigh.FindStringSubmatch(html); m != nil {
		info.Formats = append(info.Formats, model.Format{
			ID:       "mp4-high",
			URL:      m[1],
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки XNXX %s не найдены", id)
	}
	return info, nil
}

// Package pyvideo — экстрактор PyVideo pyvideo.org (1-to-1 аналог yt_dlp/extractor/pyvideo.py).
package pyvideo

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

func (e *Extractor) Name() string { return "pyvideo" }

func (e *Extractor) Domains() []string {
	return []string{"pyvideo.org", "www.pyvideo.org"}
}

var rePVPath = regexp.MustCompile(`/([^/?#]+)/([^/?#]+)\.html`)
var rePVMedia = regexp.MustCompile(`href=["'](https?://[^"']+\.(?:mp4|webm|ogv|m3u8))["']`)
var rePVTitle = regexp.MustCompile(`<h1[^>]*>([^<]+)</h1>`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePVPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := rePVPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID PyVideo из %s", u)
	}
	id := m[1] + "/" + m[2]
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка PyVideo: %w", err)
	}
	return ParseTalkHTML(string(page), id, u.String())
}

// ParseTalkHTML извлекает прямые медиа-ссылки доклада со страницы PyVideo.
func ParseTalkHTML(html, id, pageURL string) (*model.VideoInfo, error) {
	title := id
	if tm := rePVTitle.FindStringSubmatch(html); tm != nil {
		title = tm[1]
	}
	matches := rePVMedia.FindAllStringSubmatch(html, -1)
	if len(matches) == 0 {
		return nil, fmt.Errorf("медиа-ссылки PyVideo %s не найдены", id)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   "PyVideo",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "pyvideo",
	}
	for i, m := range matches {
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("direct-%d", i),
			URL:      m[1],
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720 - i*50,
		})
	}
	return info, nil
}

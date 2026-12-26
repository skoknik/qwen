// Package meipai — экстрактор Meipai meipai.com (1-to-1 аналог yt_dlp/extractor/meipai.py).
package meipai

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

func (e *Extractor) Name() string { return "meipai" }

func (e *Extractor) Domains() []string {
	return []string{"meipai.com", "www.meipai.com"}
}

var reMPID = regexp.MustCompile(`/media/(\d+)`)
var reMPVideo = regexp.MustCompile(`data-video=["'](https?://[^"']+)["']`)
var reMPTitle = regexp.MustCompile(`<meta\s+property=["']og:title["']\s+content=["']([^"']+)["']`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMPID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reMPID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Meipai из %s", u)
	}
	id := m[1]
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка Meipai: %w", err)
	}
	return ParseMediaHTML(string(page), id, u.String())
}

// ParseMediaHTML извлекает поток видео со страницы Meipai.
func ParseMediaHTML(html, id, pageURL string) (*model.VideoInfo, error) {
	vm := reMPVideo.FindStringSubmatch(html)
	if vm == nil {
		return nil, fmt.Errorf("поток Meipai %s не найден", id)
	}
	title := "Meipai " + id
	if tm := reMPTitle.FindStringSubmatch(html); tm != nil {
		title = tm[1]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   "Meipai",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "meipai",
		Formats: []model.Format{{
			ID:       "mp4",
			URL:      vm[1],
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}

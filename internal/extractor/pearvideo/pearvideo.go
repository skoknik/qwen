// Package pearvideo — экстрактор Pear Video pearvideo.com (1-to-1 аналог yt_dlp/extractor/pearvideo.py).
package pearvideo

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

func (e *Extractor) Name() string { return "pearvideo" }

func (e *Extractor) Domains() []string {
	return []string{"pearvideo.com", "www.pearvideo.com"}
}

var rePVID = regexp.MustCompile(`/video_(\d+)`)
var rePVSrc = regexp.MustCompile(`srcUrl\s*=\s*["'](https?://[^"']+\.mp4)["']`)
var rePVTitle = regexp.MustCompile(`<h1[^>]*class=["']video-tt["'][^>]*>([^<]+)</h1>`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePVID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := rePVID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Pear Video из %s", u)
	}
	id := m[1]
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка Pear Video: %w", err)
	}
	return ParseVideoHTML(string(page), id, u.String())
}

// ParseVideoHTML извлекает поток MP4 со страницы Pear Video.
func ParseVideoHTML(html, id, pageURL string) (*model.VideoInfo, error) {
	sm := rePVSrc.FindStringSubmatch(html)
	if sm == nil {
		return nil, fmt.Errorf("поток Pear Video %s не найден", id)
	}
	title := "Pear Video " + id
	if tm := rePVTitle.FindStringSubmatch(html); tm != nil {
		title = tm[1]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   "Pear Video",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "pearvideo",
		Formats: []model.Format{{
			ID:       "mp4",
			URL:      sm[1],
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}

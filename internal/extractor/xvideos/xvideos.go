// Package xvideos — экстрактор XVideos xvideos.com (1-to-1 аналог yt_dlp/extractor/xvideos.py).
package xvideos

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

func (e *Extractor) Name() string { return "xvideos" }

func (e *Extractor) Domains() []string {
	return []string{"xvideos.com", "www.xvideos.com"}
}

var reXVID = regexp.MustCompile(`/video\.?([a-z0-9]+)/`)
var reXVTitle = regexp.MustCompile(`html5player\.setVideoTitle\(['"]([^'"]+)['"]\)`)
var reXVHLS = regexp.MustCompile(`html5player\.setVideoHLS\(['"]([^'"]+)['"]\)`)
var reXVHigh = regexp.MustCompile(`html5player\.setVideoUrlHigh\(['"]([^'"]+)['"]\)`)
var reXVLow = regexp.MustCompile(`html5player\.setVideoUrlLow\(['"]([^'"]+)['"]\)`)
var reXVThumb = regexp.MustCompile(`html5player\.setThumbUrl169\(['"]([^'"]+)['"]\)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reXVID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reXVID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID XVideos из %s", u)
	}
	id := m[1]
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка XVideos: %w", err)
	}
	return ParsePlayerHTML(string(page), id, u.String())
}

// ParsePlayerHTML извлекает потоки html5player из HTML страницы XVideos.
func ParsePlayerHTML(html, id, pageURL string) (*model.VideoInfo, error) {
	title := id
	if m := reXVTitle.FindStringSubmatch(html); m != nil {
		title = m[1]
	}
	thumb := ""
	if m := reXVThumb.FindStringSubmatch(html); m != nil {
		thumb = m[1]
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      title,
		Thumbnail:  thumb,
		AgeLimit:   18,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "xvideos",
	}
	if m := reXVHLS.FindStringSubmatch(html); m != nil {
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
	if m := reXVHigh.FindStringSubmatch(html); m != nil {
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
	if m := reXVLow.FindStringSubmatch(html); m != nil {
		info.Formats = append(info.Formats, model.Format{
			ID:       "mp4-low",
			URL:      m[1],
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10360,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки XVideos %s не найдены", id)
	}
	return info, nil
}

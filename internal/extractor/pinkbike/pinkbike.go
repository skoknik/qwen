// Package pinkbike — экстрактор Pinkbike (MTB видео) pinkbike.com (1-to-1 аналог yt_dlp/extractor/pinkbike.py).
package pinkbike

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

func (e *Extractor) Name() string { return "pinkbike" }

func (e *Extractor) Domains() []string {
	return []string{"pinkbike.com", "www.pinkbike.com"}
}

var rePinkbikePath = regexp.MustCompile(`/video/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePinkbikePath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "pinkbike"
	if m := rePinkbikePath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Pinkbike: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var (
	rePBTitle   = regexp.MustCompile(`<meta[^>]+property="og:title"[^>]+content="([^"]+)"`)
	rePBThumb   = regexp.MustCompile(`<meta[^>]+property="og:image"[^>]+content="([^"]+)"`)
	rePBSources = regexp.MustCompile(`data-quality="(\d+p)"[^>]+src="(https?://[^"]+\.mp4[^"]*)"`)
)

// ParsePageHTML извлекает видеопотоки по качеству со страницы Pinkbike.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	matches := rePBSources.FindAllStringSubmatch(htmlDoc, -1)
	if len(matches) == 0 {
		return nil, fmt.Errorf("видеопотоки Pinkbike %s не найдены", id)
	}
	var formats []model.Format
	for i, m := range matches {
		formats = append(formats, model.Format{
			ID:       m[1],
			URL:      m[2],
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080 - i*100,
		})
	}
	title := "Pinkbike " + id
	if tm := rePBTitle.FindStringSubmatch(htmlDoc); tm != nil {
		title = tm[1]
	}
	thumb := ""
	if im := rePBThumb.FindStringSubmatch(htmlDoc); im != nil {
		thumb = im[1]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Thumbnail:  thumb,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "pinkbike",
		Formats:    formats,
	}, nil
}

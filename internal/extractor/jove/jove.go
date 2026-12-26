// Package jove — экстрактор JoVE (Journal of Visualized Experiments) jove.com (1-to-1 аналог yt_dlp/extractor/jove.py).
package jove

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

func (e *Extractor) Name() string { return "jove" }

func (e *Extractor) Domains() []string {
	return []string{"jove.com", "www.jove.com", "app.jove.com"}
}

var reJovePath = regexp.MustCompile(`/(?:video|t|v)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reJovePath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "jove"
	if m := reJovePath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("JoVE: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var (
	reJoveTitle  = regexp.MustCompile(`<meta[^>]+name="citation_title"[^>]+content="([^"]+)"`)
	reJoveThumb  = regexp.MustCompile(`<meta[^>]+property="og:image"[^>]+content="([^"]+)"`)
	reJoveStream = regexp.MustCompile(`(https?://[^"'\s]+\.(?:mp4|m3u8)[^"'\s]*)`)
)

// ParsePageHTML извлекает научный видеопротокол со страницы jove.com.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	sm := reJoveStream.FindStringSubmatch(htmlDoc)
	if sm == nil {
		return nil, fmt.Errorf("видео JoVE %s не найдено", id)
	}
	title := "JoVE " + id
	if tm := reJoveTitle.FindStringSubmatch(htmlDoc); tm != nil {
		title = tm[1]
	}
	thumb := ""
	if im := reJoveThumb.FindStringSubmatch(htmlDoc); im != nil {
		thumb = im[1]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Thumbnail:  thumb,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "jove",
		Formats: []model.Format{{
			ID:       "jove-mp4",
			URL:      sm[1],
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

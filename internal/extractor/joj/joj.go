// Package joj — экстрактор TV JOJ (Словакия) joj.sk (1-to-1 аналог yt_dlp/extractor/joj.py).
package joj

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

func (e *Extractor) Name() string { return "joj" }

func (e *Extractor) Domains() []string {
	return []string{"joj.sk", "www.joj.sk", "videoportal.joj.sk", "media.joj.sk"}
}

var reJojPath = regexp.MustCompile(`/(?:embed|epizody|videa|archiv)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reJojPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "joj"
	if m := reJojPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	xmlURL := fmt.Sprintf("https://media.joj.sk/services/Video.php?clip=%s", id)
	raw, err := extractor.DownloadWebpage(ctx, xmlURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("JOJ: %w", err)
	}
	return ParseVideoXML(raw, id, u.String())
}

var (
	reJojTitle  = regexp.MustCompile(`title="([^"]+)"`)
	reJojThumb  = regexp.MustCompile(`large_image="([^"]+)"`)
	reJojStream = regexp.MustCompile(`(https?://[^"'\s<>]+\.(?:m3u8|mp4)[^"'\s<>]*)`)
)

// ParseVideoXML извлекает метаданные и потоки из XML-ответа media.joj.sk.
func ParseVideoXML(raw, id, pageURL string) (*model.VideoInfo, error) {
	sm := reJojStream.FindStringSubmatch(raw)
	if sm == nil {
		return nil, fmt.Errorf("поток JOJ %s не найден", id)
	}
	title := "JOJ " + id
	if tm := reJojTitle.FindStringSubmatch(raw); tm != nil {
		title = tm[1]
	}
	thumb := ""
	if im := reJojThumb.FindStringSubmatch(raw); im != nil {
		thumb = im[1]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Thumbnail:  thumb,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "joj",
		Formats: []model.Format{{
			ID:       "joj-hls",
			URL:      sm[1],
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

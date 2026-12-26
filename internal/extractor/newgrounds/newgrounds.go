// Package newgrounds — экстрактор Newgrounds Audio & Video (1-to-1 аналог yt_dlp/extractor/newgrounds.py).
package newgrounds

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "newgrounds" }

func (e *Extractor) Domains() []string {
	return []string{"newgrounds.com"}
}

var (
	reItemID   = regexp.MustCompile(`^/(?:audio/listen|portal/view)/(\d+)`)
	reMediaURL = regexp.MustCompile(`"url"\s*:\s*"(https?:\\/\\/[^"]+\.(?:mp3|mp4)[^"]*)"`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reItemID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reItemID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("некорректный URL Newgrounds: %s", u)
	}
	body, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка страницы Newgrounds: %w", err)
	}
	return ParseHTML(body, m[1], u.String())
}

// ParseHTML извлекает аудио/видео поток из embedController на странице Newgrounds.
func ParseHTML(body, id, pageURL string) (*model.VideoInfo, error) {
	title := extractor.OGSearchTitle(body)
	if title == "" {
		title = "Newgrounds " + id
	}
	m := reMediaURL.FindStringSubmatch(body)
	if m == nil {
		return nil, fmt.Errorf("медиапоток Newgrounds %s не найден", id)
	}
	mediaURL := strings.ReplaceAll(m[1], `\/`, `/`)
	isAudio := strings.Contains(strings.ToLower(mediaURL), ".mp3")
	ext := "mp4"
	q := 10720
	if isAudio {
		ext = "mp3"
		q = 192
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Thumbnail:  extractor.OGSearchThumbnail(body),
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "newgrounds",
		Formats: []model.Format{{
			ID:       ext,
			URL:      mediaURL,
			Ext:      ext,
			Protocol: "https",
			HasVideo: !isAudio,
			HasAudio: true,
			Quality:  q,
			Label:    "newgrounds " + ext,
		}},
	}, nil
}

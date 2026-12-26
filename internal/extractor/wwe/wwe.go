// Package wwe — экстрактор WWE wwe.com/videos (1-to-1 аналог yt_dlp/extractor/wwe.py).
package wwe

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "wwe" }

func (e *Extractor) Domains() []string {
	return []string{"wwe.com", "www.wwe.com", "watch.wwe.com"}
}

var reWWEVideo = regexp.MustCompile(`/(?:videos|episode)/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reWWEVideo.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reWWEVideo.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug WWE из %s", u)
	}
	slug := m[1]
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("WWE webpage: %w", err)
	}
	return ParseWebpage(htmlDoc, slug, u.String())
}

var reWWEJSON = regexp.MustCompile(`"playlist"\s*:\s*\[\s*(\{.*?"file"\s*:\s*"[^"]+".*?\})`)

type wwePlaylistItem struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	File        string `json:"file"`
	Image       string `json:"image"`
	Duration    int    `json:"duration"`
}

// ParseWebpage извлекает метаданные и поток видео со страницы wwe.com.
func ParseWebpage(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:          id,
		Title:       extractor.OGSearchTitle(htmlDoc),
		Description: extractor.OGSearchDescription(htmlDoc),
		Thumbnail:   extractor.OGSearchThumbnail(htmlDoc),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "wwe",
	}
	if m := reWWEJSON.FindStringSubmatch(htmlDoc); m != nil {
		var it wwePlaylistItem
		if err := json.Unmarshal([]byte(m[1]), &it); err == nil && it.File != "" {
			if it.Title != "" {
				info.Title = it.Title
			}
			if it.Description != "" {
				info.Description = it.Description
			}
			if it.Duration > 0 {
				info.Duration = it.Duration
			}
			if it.Image != "" {
				info.Thumbnail = it.Image
			}
			info.Formats = append(info.Formats, model.Format{
				ID:       "wwe-hls",
				URL:      it.File,
				Ext:      "mp4",
				Protocol: "m3u8",
				HasVideo: true,
				HasAudio: true,
				Quality:  11080,
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки WWE %s не найдены", id)
	}
	return info, nil
}

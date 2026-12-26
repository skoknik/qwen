// Package sky — экстрактор Sky News / Sky Sports (1-to-1 аналог yt_dlp/extractor/sky.py).
package sky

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

func (e *Extractor) Name() string { return "sky" }

func (e *Extractor) Domains() []string {
	return []string{"news.sky.com", "skysports.com", "sky.com"}
}

var (
	reSkyPath = regexp.MustCompile(`/(?:video|watch/video|story)/`)
	reOoyala  = regexp.MustCompile(`data-video-id=["']([a-zA-Z0-9_-]{8,})["']`)
	reSkyHLS  = regexp.MustCompile(`https?://[^"'\s]+\.m3u8[^"'\s]*`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSkyPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка страницы Sky: %w", err)
	}
	return ParsePage(page, u.String())
}

// ParsePage извлекает метаданные и потоки видео со страницы Sky News / Sky Sports.
func ParsePage(page []byte, pageURL string) (*model.VideoInfo, error) {
	id := "sky"
	if m := reOoyala.FindSubmatch(page); m != nil {
		id = string(m[1])
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      "Sky Video " + id,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "sky",
	}
	var ld struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		ContentURL  string `json:"contentUrl"`
	}
	reLD := regexp.MustCompile(`(?s)<script[^>]+type=["']application/ld\+json["'][^>]*>(.*?)</script>`)
	for _, m := range reLD.FindAllSubmatch(page, 5) {
		if json.Unmarshal(m[1], &ld) == nil {
			if ld.Name != "" {
				info.Title = ld.Name
			}
			if ld.Description != "" {
				info.Description = ld.Description
			}
			if ld.ContentURL != "" {
				info.Formats = append(info.Formats, model.Format{
					ID:       "sky-ld",
					URL:      ld.ContentURL,
					Ext:      "mp4",
					Protocol: "m3u8",
					HasVideo: true,
					HasAudio: true,
					Quality:  11080,
				})
			}
		}
	}
	if len(info.Formats) == 0 {
		if m := reSkyHLS.FindSubmatch(page); m != nil {
			info.Formats = append(info.Formats, model.Format{
				ID:       "sky-hls",
				URL:      string(m[0]),
				Ext:      "mp4",
				Protocol: "m3u8",
				HasVideo: true,
				HasAudio: true,
				Quality:  10720,
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Sky не найдены на %s", pageURL)
	}
	return info, nil
}

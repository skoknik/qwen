// Package cnbc — экстрактор CNBC cnbc.com (1-to-1 аналог yt_dlp/extractor/cnbc.py).
package cnbc

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "cnbc" }

func (e *Extractor) Domains() []string {
	return []string{"cnbc.com"}
}

var reCNBCVideo = regexp.MustCompile(`/video/\d{4}/\d{2}/\d{2}/[^/]+\.html`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCNBCVideo.MatchString(u.Path) || u.Query().Get("video") != ""
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка страницы cnbc.com: %w", err)
	}
	return ParsePage(page, u.String())
}

var (
	reCNBCJSON = regexp.MustCompile(`(?s)<script[^>]+type=["']application/ld\+json["'][^>]*>(.*?)</script>`)
	reCNBCM3U8 = regexp.MustCompile(`https?://[^"'\s]+\.(?:m3u8|mp4)[^"'\s]*`)
)

// ParsePage извлекает метаданные и потоки видео со страницы cnbc.com.
func ParsePage(page []byte, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:         "cnbc",
		Title:      "CNBC Video",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "cnbc",
	}
	for _, m := range reCNBCJSON.FindAllSubmatch(page, 6) {
		var ld struct {
			ID          string `json:"identifier"`
			Name        string `json:"name"`
			Description string `json:"description"`
			ContentURL  string `json:"contentUrl"`
			Thumbnail   string `json:"thumbnailUrl"`
		}
		if json.Unmarshal(m[1], &ld) == nil && ld.ContentURL != "" {
			if ld.ID != "" {
				info.ID = ld.ID
			}
			if ld.Name != "" {
				info.Title = ld.Name
			}
			info.Description = ld.Description
			info.Thumbnail = ld.Thumbnail
			proto := "https"
			if strings.Contains(ld.ContentURL, ".m3u8") {
				proto = "m3u8"
			}
			info.Formats = append(info.Formats, model.Format{
				ID:       "cnbc-" + proto,
				URL:      ld.ContentURL,
				Ext:      "mp4",
				Protocol: proto,
				HasVideo: true,
				HasAudio: true,
				Quality:  11080,
			})
		}
	}
	if len(info.Formats) == 0 {
		if m := reCNBCM3U8.FindSubmatch(page); m != nil {
			link := string(m[0])
			proto := "https"
			if strings.Contains(link, ".m3u8") {
				proto = "m3u8"
			}
			info.Formats = append(info.Formats, model.Format{
				ID:       "cnbc-fallback",
				URL:      link,
				Ext:      "mp4",
				Protocol: proto,
				HasVideo: true,
				HasAudio: true,
				Quality:  10720,
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки CNBC не найдены на %s", pageURL)
	}
	return info, nil
}

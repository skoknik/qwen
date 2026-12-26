// Package dropout — экстрактор Dropout.tv dropout.tv (1-to-1 аналог yt_dlp/extractor/dropout.py).
package dropout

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

func (e *Extractor) Name() string { return "dropout" }

func (e *Extractor) Domains() []string {
	return []string{"dropout.tv", "www.dropout.tv", "watch.dropout.tv"}
}

var reDropoutPath = regexp.MustCompile(`/(?:videos|[^/]+/season:\d+/videos)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDropoutPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reDropoutPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug Dropout из %s", u)
	}
	slug := m[1]
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Dropout page: %w", err)
	}
	return ParseWatchHTML(htmlDoc, slug, u.String())
}

var (
	reDropoutEmbedURL = regexp.MustCompile(`embed_url\s*[:=]\s*["'](https://embed\.vhx\.tv/videos/\d+[^"']*)["']`)
	reDropoutConfig   = regexp.MustCompile(`window\.OTTData\s*=\s*(\{.*?\});`)
	reDropoutM3U8     = regexp.MustCompile(`["'](https://[^"']+\.m3u8[^"']*)["']`)
)

type dropoutOTTData struct {
	VideoID     json.Number `json:"video_id"`
	Title       string      `json:"title"`
	Description string      `json:"description"`
	Duration    float64     `json:"duration"`
	Thumbnail   string      `json:"thumbnail"`
	HLSURL      string      `json:"hls_url"`
	SeriesTitle string      `json:"series_title"`
}

// ParseWatchHTML извлекает VHX/OTT метаданные и потоки Dropout.tv из HTML.
func ParseWatchHTML(htmlDoc, fallbackID, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:          fallbackID,
		Title:       extractor.OGSearchTitle(htmlDoc),
		Description: extractor.OGSearchDescription(htmlDoc),
		Thumbnail:   extractor.OGSearchThumbnail(htmlDoc),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "dropout",
	}
	if m := reDropoutConfig.FindStringSubmatch(htmlDoc); m != nil {
		var cfg dropoutOTTData
		if err := json.Unmarshal([]byte(m[1]), &cfg); err == nil {
			if cfg.VideoID.String() != "" {
				info.ID = cfg.VideoID.String()
			}
			if cfg.Title != "" {
				info.Title = cfg.Title
			}
			if cfg.Description != "" {
				info.Description = cfg.Description
			}
			if cfg.Duration > 0 {
				info.Duration = cfg.Duration
			}
			if cfg.Thumbnail != "" {
				info.Thumbnail = cfg.Thumbnail
			}
			if cfg.SeriesTitle != "" {
				info.Uploader = cfg.SeriesTitle
			}
			if cfg.HLSURL != "" {
				info.Formats = append(info.Formats, model.Format{
					ID:       "hls",
					URL:      cfg.HLSURL,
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
		if m := reDropoutM3U8.FindStringSubmatch(htmlDoc); m != nil {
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
	}
	if len(info.Formats) == 0 {
		if m := reDropoutEmbedURL.FindStringSubmatch(htmlDoc); m != nil {
			info.Formats = append(info.Formats, model.Format{
				ID:       "vhx-embed",
				URL:      m[1],
				Ext:      "mp4",
				Protocol: "https",
				HasVideo: true,
				HasAudio: true,
				Quality:  10720,
			})
		}
	}
	if info.Title == "" {
		info.Title = "Dropout " + info.ID
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Dropout %s не найдены", info.ID)
	}
	return info, nil
}

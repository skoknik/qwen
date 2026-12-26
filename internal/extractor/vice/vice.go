// Package vice — экстрактор VICE / Motherboard video.vice.com (1-to-1 аналог yt_dlp/extractor/vice.py).
package vice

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

func (e *Extractor) Name() string { return "vice" }

func (e *Extractor) Domains() []string {
	return []string{"vice.com", "video.vice.com", "www.vice.com"}
}

var reViceSlug = regexp.MustCompile(`/(?:video|article|embed)/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reViceSlug.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "vice"
	if m := reViceSlug.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("VICE webpage: %w", err)
	}
	return ParseWebpage(htmlDoc, id, u.String())
}

var (
	reViceJSON = regexp.MustCompile(`(?s)<script[^>]+id=["']__NEXT_DATA__["'][^>]*>(\{.*?\})</script>`)
	reViceM3U8 = regexp.MustCompile(`https?://[^"'\\]+\.m3u8[^"'\\]*`)
)

type viceNextData struct {
	Props struct {
		PageProps struct {
			Video struct {
				ID          string `json:"id"`
				Title       string `json:"title"`
				Description string `json:"dek"`
				Duration    int    `json:"duration"`
				Thumbnail   string `json:"thumbnail_url"`
				StreamURL   string `json:"stream_url"`
			} `json:"video"`
		} `json:"pageProps"`
	} `json:"props"`
}

// ParseWebpage извлекает метаданные и HLS-поток из HTML-страницы VICE.
func ParseWebpage(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:          id,
		Title:       extractor.OGSearchTitle(htmlDoc),
		Description: extractor.OGSearchDescription(htmlDoc),
		Thumbnail:   extractor.OGSearchThumbnail(htmlDoc),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "vice",
	}
	if m := reViceJSON.FindStringSubmatch(htmlDoc); m != nil {
		var nd viceNextData
		if err := json.Unmarshal([]byte(m[1]), &nd); err == nil {
			v := nd.Props.PageProps.Video
			if v.ID != "" {
				info.ID = v.ID
			}
			if v.Title != "" {
				info.Title = v.Title
			}
			if v.Description != "" {
				info.Description = v.Description
			}
			if v.Duration > 0 {
				info.Duration = v.Duration
			}
			if v.Thumbnail != "" {
				info.Thumbnail = v.Thumbnail
			}
			if v.StreamURL != "" {
				info.Formats = append(info.Formats, model.Format{
					ID:       "hls",
					URL:      v.StreamURL,
					Ext:      "mp4",
					Protocol: "m3u8",
					HasVideo: true,
					HasAudio: true,
					Quality:  10720,
				})
			}
		}
	}
	if len(info.Formats) == 0 {
		if m3u8 := reViceM3U8.FindString(htmlDoc); m3u8 != "" {
			clean := strings.ReplaceAll(m3u8, `\u002F`, "/")
			info.Formats = append(info.Formats, model.Format{
				ID:       "hls-fallback",
				URL:      clean,
				Ext:      "mp4",
				Protocol: "m3u8",
				HasVideo: true,
				HasAudio: true,
				Quality:  10720,
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки VICE %s не найдены", id)
	}
	return info, nil
}

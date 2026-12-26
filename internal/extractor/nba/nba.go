// Package nba — экстрактор NBA nba.com/watch (1-to-1 аналог yt_dlp/extractor/nba.py).
package nba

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

func (e *Extractor) Name() string { return "nba" }

func (e *Extractor) Domains() []string {
	return []string{"nba.com", "www.nba.com", "watch.nba.com"}
}

var reNBAVideo = regexp.MustCompile(`/watch/video/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNBAVideo.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reNBAVideo.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug NBA из %s", u)
	}
	slug := m[1]
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("NBA webpage: %w", err)
	}
	return ParseWebpage(htmlDoc, slug, u.String())
}

var reNBANext = regexp.MustCompile(`(?s)<script[^>]+id=["']__NEXT_DATA__["'][^>]*>(\{.*?\})</script>`)

type nbaNextData struct {
	Props struct {
		PageProps struct {
			Video struct {
				ID          string `json:"id"`
				Title       string `json:"title"`
				Description string `json:"description"`
				Duration    int    `json:"duration"`
				VideoURL    string `json:"videoUrl"`
				HLSURL      string `json:"hlsUrl"`
			} `json:"video"`
		} `json:"pageProps"`
	} `json:"props"`
}

// ParseWebpage извлекает метаданные и потоки видео со страницы nba.com/watch.
func ParseWebpage(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:          id,
		Title:       extractor.OGSearchTitle(htmlDoc),
		Description: extractor.OGSearchDescription(htmlDoc),
		Thumbnail:   extractor.OGSearchThumbnail(htmlDoc),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "nba",
	}
	if m := reNBANext.FindStringSubmatch(htmlDoc); m != nil {
		var nd nbaNextData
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
			if v.HLSURL != "" {
				info.Formats = append(info.Formats, model.Format{
					ID:       "nba-hls",
					URL:      v.HLSURL,
					Ext:      "mp4",
					Protocol: "m3u8",
					HasVideo: true,
					HasAudio: true,
					Quality:  11080,
				})
			}
			if v.VideoURL != "" {
				proto := "https"
				if strings.Contains(v.VideoURL, ".m3u8") {
					proto = "m3u8"
				}
				info.Formats = append(info.Formats, model.Format{
					ID:       "nba-mp4",
					URL:      v.VideoURL,
					Ext:      "mp4",
					Protocol: proto,
					HasVideo: true,
					HasAudio: true,
					Quality:  10720,
				})
			}
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки NBA %s не найдены", id)
	}
	return info, nil
}

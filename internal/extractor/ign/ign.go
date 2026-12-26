// Package ign — экстрактор IGN ign.com/videos (1-to-1 аналог yt_dlp/extractor/ign.py).
package ign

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

func (e *Extractor) Name() string { return "ign" }

func (e *Extractor) Domains() []string {
	return []string{"ign.com", "www.ign.com"}
}

var reIGNSlug = regexp.MustCompile(`/videos/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reIGNSlug.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reIGNSlug.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug IGN из %s", u)
	}
	slug := m[1]
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("IGN webpage: %w", err)
	}
	return ParseWebpage(htmlDoc, slug, u.String())
}

var reIGNNextData = regexp.MustCompile(`(?s)<script[^>]+id=["']__NEXT_DATA__["'][^>]*>(\{.*?\})</script>`)

type ignNextData struct {
	Props struct {
		PageProps struct {
			Video struct {
				ID          string `json:"id"`
				Title       string `json:"title"`
				Description string `json:"description"`
				Duration    int    `json:"duration"`
				M3U8URL     string `json:"m3u8Url"`
				Assets      []struct {
					URL    string `json:"url"`
					Width  int    `json:"width"`
					Height int    `json:"height"`
					FPS    int    `json:"fps"`
				} `json:"assets"`
			} `json:"video"`
		} `json:"pageProps"`
	} `json:"props"`
}

// ParseWebpage разбирает __NEXT_DATA__ и потоки видео IGN.
func ParseWebpage(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:          id,
		Title:       extractor.OGSearchTitle(htmlDoc),
		Description: extractor.OGSearchDescription(htmlDoc),
		Thumbnail:   extractor.OGSearchThumbnail(htmlDoc),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "ign",
	}
	if m := reIGNNextData.FindStringSubmatch(htmlDoc); m != nil {
		var nd ignNextData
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
			if v.M3U8URL != "" {
				info.Formats = append(info.Formats, model.Format{
					ID:       "ign-hls",
					URL:      v.M3U8URL,
					Ext:      "mp4",
					Protocol: "m3u8",
					HasVideo: true,
					HasAudio: true,
					Quality:  11080,
				})
			}
			for i, a := range v.Assets {
				if a.URL == "" {
					continue
				}
				proto := "https"
				if strings.Contains(a.URL, ".m3u8") {
					proto = "m3u8"
				}
				info.Formats = append(info.Formats, model.Format{
					ID:       fmt.Sprintf("ign-%dp-%d", a.Height, i),
					URL:      a.URL,
					Ext:      "mp4",
					Protocol: proto,
					Width:    a.Width,
					Height:   a.Height,
					FPS:      float64(a.FPS),
					HasVideo: true,
					HasAudio: true,
					Quality:  10000 + a.Height,
				})
			}
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки IGN %s не найдены", id)
	}
	return info, nil
}

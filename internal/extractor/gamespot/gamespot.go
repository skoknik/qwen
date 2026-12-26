// Package gamespot — экстрактор GameSpot gamespot.com/videos (1-to-1 аналог yt_dlp/extractor/gamespot.py).
package gamespot

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net/url"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "gamespot" }

func (e *Extractor) Domains() []string {
	return []string{"gamespot.com", "www.gamespot.com"}
}

var reGameSpotID = regexp.MustCompile(`/videos/[^/]+/(2300-\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reGameSpotID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reGameSpotID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID GameSpot из %s", u)
	}
	id := m[1]
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("GameSpot webpage: %w", err)
	}
	return ParseWebpage(htmlDoc, id, u.String())
}

var reGSDataVideo = regexp.MustCompile(`data-video=["'](\{.*?\})["']`)

type gsVideoAttr struct {
	Title       string            `json:"title"`
	Description string            `json:"deck"`
	Duration    int               `json:"lengthSeconds"`
	VideoStreams map[string]string `json:"videoStreams"`
}

// ParseWebpage извлекает метаданные и videoStreams из data-video страницы GameSpot.
func ParseWebpage(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:          id,
		Title:       extractor.OGSearchTitle(htmlDoc),
		Description: extractor.OGSearchDescription(htmlDoc),
		Thumbnail:   extractor.OGSearchThumbnail(htmlDoc),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "gamespot",
	}
	if m := reGSDataVideo.FindStringSubmatch(htmlDoc); m != nil {
		unesc := html.UnescapeString(m[1])
		var gv gsVideoAttr
		if err := json.Unmarshal([]byte(unesc), &gv); err == nil {
			if gv.Title != "" {
				info.Title = gv.Title
			}
			if gv.Description != "" {
				info.Description = gv.Description
			}
			if gv.Duration > 0 {
				info.Duration = gv.Duration
			}
			for key, streamURL := range gv.VideoStreams {
				if streamURL == "" {
					continue
				}
				proto := "https"
				if key == "adaptive_stream" {
					proto = "m3u8"
				}
				q := 10720
				if key == "f4m_stream" || key == "hd_stream" || key == "adaptive_stream" {
					q = 11080
				}
				info.Formats = append(info.Formats, model.Format{
					ID:       "gs-" + key,
					URL:      streamURL,
					Ext:      "mp4",
					Protocol: proto,
					HasVideo: true,
					HasAudio: true,
					Quality:  q,
				})
			}
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки GameSpot %s не найдены", id)
	}
	return info, nil
}

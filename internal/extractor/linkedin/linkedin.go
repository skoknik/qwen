// Package linkedin — экстрактор LinkedIn (1-to-1 аналог yt_dlp/extractor/linkedin.py).
package linkedin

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

func (e *Extractor) Name() string { return "linkedin" }

func (e *Extractor) Domains() []string {
	return []string{"linkedin.com"}
}

var (
	rePostID     = regexp.MustCompile(`(?:activity|ugcPost)[:/-](\d+)`)
	reDataSource = regexp.MustCompile(`data-sources="([^"]+)"`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePostID.MatchString(u.Path) || regexp.MustCompile(`/posts/`).MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	body, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка страницы LinkedIn: %w", err)
	}
	id := ""
	if m := rePostID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	return ParseHTML(body, id, u.String())
}

type liSource struct {
	Src     string `json:"src"`
	Type    string `json:"type"`
	Bitrate int64  `json:"data-bitrate"`
}

// ParseHTML извлекает видеопотоки из атрибута data-sources HTML-страницы LinkedIn.
func ParseHTML(body, id, pageURL string) (*model.VideoInfo, error) {
	title := extractor.OGSearchTitle(body)
	if title == "" {
		title = "LinkedIn " + id
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      title,
		Thumbnail:  extractor.OGSearchThumbnail(body),
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "linkedin",
	}

	if m := reDataSource.FindStringSubmatch(body); m != nil {
		var sources []liSource
		if err := json.Unmarshal([]byte(html.UnescapeString(m[1])), &sources); err == nil {
			for i, s := range sources {
				if s.Src == "" {
					continue
				}
				info.Formats = append(info.Formats, model.Format{
					ID:       fmt.Sprintf("mp4-%d", i),
					URL:      s.Src,
					Ext:      "mp4",
					MIMEType: s.Type,
					Protocol: "https",
					TBR:      float64(s.Bitrate) / 1000.0,
					HasVideo: true,
					HasAudio: true,
					Quality:  10000 + int(s.Bitrate/10000),
					Label:    "linkedin mp4",
				})
			}
		}
	}
	if len(info.Formats) == 0 {
		if ogv := extractor.OGSearchVideoURL(body); ogv != "" {
			info.Formats = append(info.Formats, model.Format{
				ID:       "og-video",
				URL:      ogv,
				Ext:      "mp4",
				Protocol: "https",
				HasVideo: true,
				HasAudio: true,
				Quality:  10720,
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("видео LinkedIn не найдено")
	}
	return info, nil
}

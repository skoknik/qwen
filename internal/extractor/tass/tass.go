// Package tass — экстрактор ТАСС tass.ru / tass.com (1-to-1 аналог yt_dlp/extractor/tass.py).
package tass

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

func (e *Extractor) Name() string { return "tass" }

func (e *Extractor) Domains() []string {
	return []string{"tass.ru", "www.tass.ru", "tass.com", "www.tass.com"}
}

var reTassID = regexp.MustCompile(`/[^/]+/(\d{6,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTassID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reTassID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID ТАСС из %s", u)
	}
	id := m[1]
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("ТАСС page: %w", err)
	}
	return ParseArticleHTML(htmlDoc, id, u.String())
}

var (
	reTassSources = regexp.MustCompile(`sources\s*:\s*(\[[^\]]+\])`)
	reTassMP4     = regexp.MustCompile(`["'](https?://[^"']+\.(?:mp4|m3u8)[^"']*)["']`)
)

type tassSource struct {
	File  string `json:"file"`
	Label string `json:"label"`
}

// ParseArticleHTML извлекает медиапотоки ТАСС из HTML-страницы новости.
func ParseArticleHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:          id,
		Title:       extractor.OGSearchTitle(htmlDoc),
		Description: extractor.OGSearchDescription(htmlDoc),
		Thumbnail:   extractor.OGSearchThumbnail(htmlDoc),
		Uploader:    "TASS",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "tass",
	}
	if m := reTassSources.FindStringSubmatch(htmlDoc); m != nil {
		var srcs []tassSource
		if err := json.Unmarshal([]byte(m[1]), &srcs); err == nil {
			for i, s := range srcs {
				if s.File == "" {
					continue
				}
				proto := "https"
				if strings.Contains(s.File, ".m3u8") {
					proto = "m3u8"
				}
				fid := s.Label
				if fid == "" {
					fid = fmt.Sprintf("tass-%d", i)
				}
				info.Formats = append(info.Formats, model.Format{
					ID:       fid,
					Label:    s.Label,
					URL:      s.File,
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
		for i, m := range reTassMP4.FindAllStringSubmatch(htmlDoc, 5) {
			proto := "https"
			if strings.Contains(m[1], ".m3u8") {
				proto = "m3u8"
			}
			info.Formats = append(info.Formats, model.Format{
				ID:       fmt.Sprintf("stream-%d", i),
				URL:      m[1],
				Ext:      "mp4",
				Protocol: proto,
				HasVideo: true,
				HasAudio: true,
				Quality:  10720,
			})
		}
	}
	if info.Title == "" {
		info.Title = "TASS " + id
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("видеопотоки ТАСС %s не найдены", id)
	}
	return info, nil
}

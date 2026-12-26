// Package gbnews — экстрактор GB News gbnews.com (1-to-1 аналог yt_dlp/extractor/gbnews.py).
package gbnews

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

func (e *Extractor) Name() string { return "gbnews" }

func (e *Extractor) Domains() []string {
	return []string{"gbnews.com", "www.gbnews.com", "gbnews.uk", "www.gbnews.uk"}
}

var reGBNewsPath = regexp.MustCompile(`/(?:news|shows|watch|podcasts|opinion|sport|lifestyle)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reGBNewsPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "gbnews"
	if m := reGBNewsPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("GBNews: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var (
	reGBNewsNext = regexp.MustCompile(`(?s)<script[^>]+id="__NEXT_DATA__"[^>]*>(\{.*?\})</script>`)
	reGBNewsM3U8 = regexp.MustCompile(`(https?://[^"'\\\s]+\.m3u8[^"'\\\s]*)`)
)

type gbNewsNext struct {
	Props struct {
		PageProps struct {
			Article struct {
				ID          string  `json:"id"`
				Title       string  `json:"headline"`
				Description string  `json:"subheadline"`
				Duration    float64 `json:"duration"`
				Thumbnail   string  `json:"thumbnail"`
				StreamURL   string  `json:"streamUrl"`
			} `json:"article"`
		} `json:"pageProps"`
	} `json:"props"`
}

// ParsePageHTML извлекает видеопоток GB News из HTML / __NEXT_DATA__.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:         id,
		Title:      "GB News " + id,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "gbnews",
	}
	if m := reGBNewsNext.FindStringSubmatch(htmlDoc); m != nil {
		var nd gbNewsNext
		if json.Unmarshal([]byte(m[1]), &nd) == nil {
			a := nd.Props.PageProps.Article
			if a.ID != "" {
				info.ID = a.ID
			}
			if a.Title != "" {
				info.Title = a.Title
			}
			info.Description = a.Description
			info.Duration = a.Duration
			info.Thumbnail = a.Thumbnail
			if a.StreamURL != "" {
				info.Formats = append(info.Formats, model.Format{
					ID:       "gbnews-hls",
					URL:      a.StreamURL,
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
		if m := reGBNewsM3U8.FindStringSubmatch(htmlDoc); m != nil {
			info.Formats = append(info.Formats, model.Format{
				ID:       "gbnews-hls",
				URL:      m[1],
				Ext:      "mp4",
				Protocol: "m3u8",
				HasVideo: true,
				HasAudio: true,
				Quality:  10720,
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("поток GB News %s не найден", id)
	}
	return info, nil
}

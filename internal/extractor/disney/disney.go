// Package disney — экстрактор Disney Video video.disney.com (1-to-1 аналог yt_dlp/extractor/disney.py).
package disney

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

func (e *Extractor) Name() string { return "disney" }

func (e *Extractor) Domains() []string {
	return []string{"video.disney.com", "videos.disney.com", "disney.com", "www.disney.com"}
}

var reDisneySlug = regexp.MustCompile(`/watch/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDisneySlug.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reDisneySlug.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug Disney из %s", u)
	}
	slug := m[1]
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Disney page: %w", err)
	}
	return ParseGrillHTML(htmlDoc, slug, u.String())
}

var reDisneyGrill = regexp.MustCompile(`Grill\.burger\s*=\s*(\{.*?\});`)

type disneyBurger struct {
	Stack []struct {
		Data []struct {
			ID          string  `json:"id"`
			Title       string  `json:"title"`
			Description string  `json:"description"`
			DurationSec float64 `json:"duration_sec"`
			Thumb       string  `json:"thumb"`
			Flavors     []struct {
				Format string `json:"format"`
				URL    string `json:"url"`
				Width  int    `json:"width"`
				Height int    `json:"height"`
			} `json:"flavors"`
		} `json:"data"`
	} `json:"stack"`
}

// ParseGrillHTML разбирает Grill.burger JSON со страницы video.disney.com.
func ParseGrillHTML(htmlDoc, fallbackID, pageURL string) (*model.VideoInfo, error) {
	m := reDisneyGrill.FindStringSubmatch(htmlDoc)
	if m == nil {
		return nil, fmt.Errorf("Grill.burger Disney %s не найден", fallbackID)
	}
	var b disneyBurger
	if err := json.Unmarshal([]byte(m[1]), &b); err != nil {
		return nil, fmt.Errorf("разбор JSON Disney: %w", err)
	}
	for _, st := range b.Stack {
		for _, item := range st.Data {
			if len(item.Flavors) == 0 {
				continue
			}
			id := item.ID
			if id == "" {
				id = fallbackID
			}
			info := &model.VideoInfo{
				ID:          id,
				Title:       item.Title,
				Description: item.Description,
				Duration:    item.DurationSec,
				Thumbnail:   item.Thumb,
				Uploader:    "Disney",
				URL:         pageURL,
				WebpageURL:  pageURL,
				Extractor:   "disney",
			}
			for i, fl := range item.Flavors {
				if fl.URL == "" {
					continue
				}
				proto := "https"
				if fl.Format == "m3u8" || fl.Format == "hls" {
					proto = "m3u8"
				}
				q := 10000 + fl.Height
				if fl.Height == 0 {
					q = 10720
				}
				info.Formats = append(info.Formats, model.Format{
					ID:       fmt.Sprintf("disney-%d", i),
					URL:      fl.URL,
					Ext:      "mp4",
					Protocol: proto,
					Width:    fl.Width,
					Height:   fl.Height,
					HasVideo: true,
					HasAudio: true,
					Quality:  q,
				})
			}
			if len(info.Formats) > 0 {
				return info, nil
			}
		}
	}
	return nil, fmt.Errorf("потоки Disney %s не найдены", fallbackID)
}

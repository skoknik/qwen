// Package cbsnews — экстрактор CBS News cbsnews.com (1-to-1 аналог yt_dlp/extractor/cbsnews.py).
package cbsnews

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

func (e *Extractor) Name() string { return "cbsnews" }

func (e *Extractor) Domains() []string {
	return []string{"cbsnews.com"}
}

var (
	reCBSNewsPath = regexp.MustCompile(`/(?:video|news|live)/[^/]+`)
	reDefaultItem = regexp.MustCompile(`(?s)CBSNEWS\.defaultPayload\s*=\s*(\{.*?\});`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCBSNewsPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка страницы cbsnews.com: %w", err)
	}
	return ParsePage(page, u.String())
}

type cbsNewsPayload struct {
	Items []struct {
		ID          string `json:"id"`
		Title       string `json:"title"`
		Description string `json:"description"`
		Duration    int    `json:"duration"`
		Image       string `json:"image"`
		Video       string `json:"video"`
		VideoMP4    string `json:"video2"`
	} `json:"items"`
}

// ParsePage извлекает CBSNEWS.defaultPayload со страницы cbsnews.com.
func ParsePage(page []byte, pageURL string) (*model.VideoInfo, error) {
	m := reDefaultItem.FindSubmatch(page)
	if m == nil {
		return nil, fmt.Errorf("CBSNEWS.defaultPayload не найден на %s", pageURL)
	}
	var p cbsNewsPayload
	if err := json.Unmarshal(m[1], &p); err != nil {
		return nil, fmt.Errorf("разбор JSON CBS News: %w", err)
	}
	if len(p.Items) == 0 {
		return nil, fmt.Errorf("видео CBS News не найдено")
	}
	it := p.Items[0]
	info := &model.VideoInfo{
		ID:          it.ID,
		Title:       it.Title,
		Description: it.Description,
		Duration:    float64(it.Duration),
		Thumbnail:   it.Image,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "cbsnews",
	}
	if it.Video != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      it.Video,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if it.VideoMP4 != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "mp4",
			URL:      it.VideoMP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки CBS News %s не найдены", it.ID)
	}
	return info, nil
}

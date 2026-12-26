// Package huajiao — экстрактор Huajiao Live (Китай) huajiao.com (1-to-1 аналог yt_dlp/extractor/huajiao.py).
package huajiao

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

func (e *Extractor) Name() string { return "huajiao" }

func (e *Extractor) Domains() []string {
	return []string{"huajiao.com", "www.huajiao.com"}
}

var reHuajiaoPath = regexp.MustCompile(`/l/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reHuajiaoPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "huajiao"
	if m := reHuajiaoPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Huajiao: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var reHJFeed = regexp.MustCompile(`(?s)var\s+_DATA\s*=\s*(\{.*?\});`)

type hjData struct {
	Feed struct {
		Title    string  `json:"title"`
		Duration float64 `json:"duration"`
		Image    string  `json:"image"`
		M3U8     string  `json:"m3u8"`
	} `json:"feed"`
	Author struct {
		Nickname string `json:"nickname"`
	} `json:"author"`
}

// ParsePageHTML разбирает _DATA страницы трансляции Huajiao.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	m := reHJFeed.FindStringSubmatch(htmlDoc)
	if m == nil {
		return nil, fmt.Errorf("данные Huajiao %s не найдены", id)
	}
	var d hjData
	if err := json.Unmarshal([]byte(m[1]), &d); err != nil {
		return nil, fmt.Errorf("разбор JSON Huajiao: %w", err)
	}
	if d.Feed.M3U8 == "" {
		return nil, fmt.Errorf("M3U8-поток Huajiao %s не найден", id)
	}
	title := d.Feed.Title
	if title == "" {
		title = "Huajiao " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   d.Author.Nickname,
		Duration:   d.Feed.Duration,
		Thumbnail:  d.Feed.Image,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "huajiao",
		Formats: []model.Format{{
			ID:       "huajiao-hls",
			URL:      d.Feed.M3U8,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}

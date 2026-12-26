// Package heise — экстрактор heise online heise.de (1-to-1 аналог yt_dlp/extractor/heise.py).
package heise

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

func (e *Extractor) Name() string { return "heise" }

func (e *Extractor) Domains() []string {
	return []string{"heise.de", "www.heise.de"}
}

var reHeiseID = regexp.MustCompile(`-(\d+)\.html`)
var reHeiseContainer = regexp.MustCompile(`data-container=["'](\d+)["'][^>]+data-sequenz=["'](\d+)["']`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reHeiseID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка heise: %w", err)
	}
	cm := reHeiseContainer.FindSubmatch(page)
	if cm == nil {
		return nil, fmt.Errorf("контейнер видео heise не найден на %s", u)
	}
	apiURL := fmt.Sprintf("https://www.heise.de/videout/feed?container=%s&sequenz=%s", cm[1], cm[2])
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("heise API: %w", err)
	}
	return ParseFeedJSON(raw, string(cm[1]), u.String())
}

type heiseFeed struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	Formats     map[string]map[string]struct {
		URL    string `json:"url"`
		Width  int    `json:"width"`
		Height int    `json:"height"`
	} `json:"formats"`
}

// ParseFeedJSON разбирает JSON видеофида heise.de.
func ParseFeedJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var feed heiseFeed
	if err := json.Unmarshal(data, &feed); err != nil {
		return nil, fmt.Errorf("разбор JSON heise: %w", err)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       feed.Title,
		Description: feed.Description,
		Duration:    feed.Duration,
		Thumbnail:   feed.Poster,
		Uploader:    "heise online",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "heise",
	}
	for container, qualities := range feed.Formats {
		for qName, q := range qualities {
			if q.URL == "" {
				continue
			}
			info.Formats = append(info.Formats, model.Format{
				ID:       container + "-" + qName,
				Label:    qName,
				URL:      q.URL,
				Ext:      "mp4",
				Protocol: "https",
				Width:    q.Width,
				Height:   q.Height,
				HasVideo: true,
				HasAudio: true,
				Quality:  10000 + q.Height,
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки heise %s не найдены", id)
	}
	return info, nil
}

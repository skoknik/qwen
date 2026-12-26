// Package tv5mondeplus — экстрактор TV5MONDEplus tv5mondeplus.com (1-to-1 аналог yt_dlp/extractor/tv5mondeplus.py).
package tv5mondeplus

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

func (e *Extractor) Name() string { return "tv5mondeplus" }

func (e *Extractor) Domains() []string {
	return []string{"tv5mondeplus.com", "www.tv5mondeplus.com"}
}

var reTV5Slug = regexp.MustCompile(`/player/([a-zA-Z0-9_-]+)|/toutes-les-videos/[^/]+/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTV5Slug.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reTV5Slug.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID TV5MONDEplus из %s", u)
	}
	id := m[1]
	if id == "" {
		id = m[2]
	}
	apiURL := "https://api.tv5mondeplus.com/v1/assets/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("TV5MONDEplus API: %w", err)
	}
	return ParseAssetJSON(raw, id, u.String())
}

type tv5Asset struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	Streams     []struct {
		Type string `json:"type"`
		URL  string `json:"url"`
	} `json:"streams"`
}

// ParseAssetJSON разбирает JSON ассета TV5MONDEplus.
func ParseAssetJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var a tv5Asset
	if err := json.Unmarshal(data, &a); err != nil {
		return nil, fmt.Errorf("разбор JSON TV5MONDEplus: %w", err)
	}
	id := a.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       a.Title,
		Description: a.Description,
		Duration:    a.Duration,
		Thumbnail:   a.Poster,
		Uploader:    "TV5MONDEplus",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "tv5mondeplus",
	}
	for i, s := range a.Streams {
		if s.URL == "" {
			continue
		}
		proto := "m3u8"
		if s.Type == "dash" {
			proto = "dash"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("tv5-%d", i),
			URL:      s.URL,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки TV5MONDEplus %s не найдены", id)
	}
	return info, nil
}

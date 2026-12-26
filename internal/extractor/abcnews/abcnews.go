// Package abcnews — экстрактор ABC News abcnews.go.com (1-to-1 аналог yt_dlp/extractor/abcnews.py).
package abcnews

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

func (e *Extractor) Name() string { return "abcnews" }

func (e *Extractor) Domains() []string {
	return []string{"abcnews.go.com", "abcnews.com"}
}

var reABCNewsID = regexp.MustCompile(`/(?:video/embed|[^/]+/video/[^/]+)-(\d{6,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reABCNewsID.MatchString(u.Path) || u.Query().Get("id") != ""
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("id")
	if id == "" {
		if m := reABCNewsID.FindStringSubmatch(u.Path); m != nil {
			id = m[1]
		}
	}
	if id == "" {
		return nil, fmt.Errorf("не удалось извлечь ID ABC News из %s", u)
	}
	apiURL := "https://abcnews.go.com/video/itemfeed?id=" + url.QueryEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("ABC News itemfeed: %w", err)
	}
	return ParseItemFeed(raw, id, u.String())
}

type abcNewsFeed struct {
	Channel struct {
		Item struct {
			Title       string `json:"title"`
			Description string `json:"description"`
			Duration    int    `json:"duration"`
			Thumbnail   string `json:"thumbnail"`
			Media       []struct {
				URL     string `json:"url"`
				Type    string `json:"type"`
				Height  int    `json:"height"`
				Width   int    `json:"width"`
				Bitrate int    `json:"bitrate"`
			} `json:"media"`
		} `json:"item"`
	} `json:"channel"`
}

// ParseItemFeed разбирает JSON-ленту видео abcnews.go.com/video/itemfeed.
func ParseItemFeed(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var f abcNewsFeed
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("разбор JSON ABC News: %w", err)
	}
	it := f.Channel.Item
	info := &model.VideoInfo{
		ID:          id,
		Title:       it.Title,
		Description: it.Description,
		Duration:    float64(it.Duration),
		Thumbnail:   it.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "abcnews",
	}
	for i, m := range it.Media {
		if m.URL == "" {
			continue
		}
		proto := "https"
		if strings.Contains(m.URL, ".m3u8") || strings.Contains(m.Type, "mpegurl") {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("abcnews-%d", i),
			URL:      m.URL,
			Ext:      "mp4",
			Protocol: proto,
			Width:    m.Width,
			Height:   m.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + m.Height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки ABC News %s не найдены", id)
	}
	return info, nil
}

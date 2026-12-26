// Package amp — экстрактор Akamai Media Player RSS/JSON фидов (1-to-1 аналог yt_dlp/extractor/amp.py).
package amp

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

func (e *Extractor) Name() string { return "amp" }

func (e *Extractor) Domains() []string {
	return []string{"amp.akamaized.net", "media.amp.akamaized.net"}
}

var reAMPPath = regexp.MustCompile(`/([A-Za-z0-9_-]+)\.(?:json|xml|rss)$`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAMPPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "amp"
	if m := reAMPPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	raw, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("AMP: %w", err)
	}
	return ParseFeedJSON(raw, id, u.String())
}

type ampFeed struct {
	Channel struct {
		Item struct {
			GUID        string  `json:"guid"`
			Title       string  `json:"title"`
			Description string  `json:"description"`
			Duration    float64 `json:"duration"`
			Thumbnail   string  `json:"thumbnail"`
			Streams     []struct {
				URL    string `json:"url"`
				Type   string `json:"type"`
				Height int    `json:"height"`
			} `json:"streams"`
		} `json:"item"`
	} `json:"channel"`
}

// ParseFeedJSON разбирает JSON-фид Akamai Media Player (AMP).
func ParseFeedJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var feed ampFeed
	if err := json.Unmarshal([]byte(raw), &feed); err != nil {
		return nil, fmt.Errorf("разбор JSON AMP: %w", err)
	}
	item := feed.Channel.Item
	if item.GUID != "" {
		id = item.GUID
	}
	var formats []model.Format
	for i, s := range item.Streams {
		if s.URL == "" {
			continue
		}
		ext := "mp4"
		proto := "https"
		if s.Type == "application/x-mpegURL" || regexp.MustCompile(`\.m3u8`).MatchString(s.URL) {
			ext = "m3u8"
			proto = "m3u8_native"
		}
		q := 10720
		if s.Height > 0 {
			q = 10000 + s.Height
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("amp-%d", i+1),
			URL:      s.URL,
			Ext:      ext,
			Protocol: proto,
			Height:   s.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  q,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки AMP %s не найдены", id)
	}
	title := item.Title
	if title == "" {
		title = "AMP " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: item.Description,
		Duration:    item.Duration,
		Thumbnail:   item.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "amp",
		Formats:     formats,
	}, nil
}

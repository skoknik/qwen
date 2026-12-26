// Package foxnews — экстрактор Fox News foxnews.com (1-to-1 аналог yt_dlp/extractor/foxnews.py).
package foxnews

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

func (e *Extractor) Name() string { return "foxnews" }

func (e *Extractor) Domains() []string {
	return []string{"foxnews.com", "video.foxnews.com", "foxbusiness.com", "video.foxbusiness.com"}
}

var reFoxNewsID = regexp.MustCompile(`/(?:video|v)/(\d{8,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reFoxNewsID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reFoxNewsID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Fox News из %s", u)
	}
	id := m[1]
	apiURL := "https://video.foxnews.com/v/feed/video/" + id + ".js?template=fox"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Fox News feed API: %w", err)
	}
	return ParseFeedJSON(raw, id, u.String())
}

type foxNewsFeed struct {
	Channel struct {
		Item struct {
			Title       string `json:"title"`
			Description string `json:"description"`
			MediaGroup  struct {
				Content []struct {
					URL      string `json:"url"`
					Type     string `json:"type"`
					Duration int    `json:"duration"`
					Height   int    `json:"height"`
				} `json:"media-content"`
			} `json:"media-group"`
		} `json:"item"`
	} `json:"channel"`
}

// ParseFeedJSON разбирает JSON-ленту video.foxnews.com/v/feed/video/<id>.js.
func ParseFeedJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var f foxNewsFeed
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("разбор JSON Fox News: %w", err)
	}
	it := f.Channel.Item
	info := &model.VideoInfo{
		ID:          id,
		Title:       it.Title,
		Description: it.Description,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "foxnews",
	}
	for i, c := range it.MediaGroup.Content {
		if c.URL == "" {
			continue
		}
		if info.Duration == 0 && c.Duration > 0 {
			info.Duration = c.Duration
		}
		proto := "https"
		if strings.Contains(c.URL, ".m3u8") || strings.Contains(c.Type, "mpegurl") {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("foxnews-%d", i),
			URL:      c.URL,
			Ext:      "mp4",
			Protocol: proto,
			Height:   c.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + c.Height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Fox News %s не найдены", id)
	}
	return info, nil
}

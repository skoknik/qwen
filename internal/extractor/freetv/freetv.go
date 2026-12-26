// Package freetv — экстрактор FreeTV (Израиль) freetv.tv (1-to-1 аналог yt_dlp/extractor/freetv.py).
package freetv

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

func (e *Extractor) Name() string { return "freetv" }

func (e *Extractor) Domains() []string {
	return []string{"freetv.tv", "www.freetv.tv", "web.freetv.tv"}
}

var reFreeTVPath = regexp.MustCompile(`/(?:watch|vod|series|movies)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reFreeTVPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "freetv"
	if m := reFreeTVPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://api.freetv.tv/v1/catalog/items/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("FreeTV: %w", err)
	}
	return ParseItemJSON(raw, id, u.String())
}

type freeTVItem struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	StreamURL   string  `json:"streamUrl"`
}

// ParseItemJSON разбирает JSON-метаданные видео FreeTV.
func ParseItemJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var item freeTVItem
	if err := json.Unmarshal([]byte(raw), &item); err != nil {
		return nil, fmt.Errorf("разбор JSON FreeTV: %w", err)
	}
	if item.StreamURL == "" {
		return nil, fmt.Errorf("поток FreeTV %s не найден", id)
	}
	title := item.Title
	if title == "" {
		title = "FreeTV " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: item.Description,
		Duration:    item.Duration,
		Thumbnail:   item.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "freetv",
		Formats: []model.Format{{
			ID:       "freetv-hls",
			URL:      item.StreamURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

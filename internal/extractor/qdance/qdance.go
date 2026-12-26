// Package qdance — экстрактор Q-dance Network (фестивали электронной музыки) q-dance.com (1-to-1 аналог yt_dlp/extractor/qdance.py).
package qdance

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

func (e *Extractor) Name() string { return "qdance" }

func (e *Extractor) Domains() []string {
	return []string{"q-dance.com", "www.q-dance.com"}
}

var reQDancePath = regexp.MustCompile(`/network/(?:library|live)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reQDancePath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "qdance"
	if m := reQDancePath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://dc9h6qmsoymbq.cloudfront.net/api/content/videos/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Q-dance: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type qdanceVideo struct {
	Data struct {
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"durationInSeconds"`
		Thumbnail   string  `json:"thumbnail"`
		StreamURL   string  `json:"streamUrl"`
	} `json:"data"`
}

// ParseVideoJSON разбирает JSON-метаданные сета Q-dance Network.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v qdanceVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Q-dance: %w", err)
	}
	if v.Data.StreamURL == "" {
		return nil, fmt.Errorf("поток Q-dance %s не найден", id)
	}
	title := v.Data.Title
	if title == "" {
		title = "Q-dance " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Data.Description,
		Duration:    v.Data.Duration,
		Thumbnail:   v.Data.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "qdance",
		Formats: []model.Format{{
			ID:       "qdance-hls",
			URL:      v.Data.StreamURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

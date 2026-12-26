// Package metacritic — экстрактор Metacritic metacritic.com (1-to-1 аналог yt_dlp/extractor/metacritic.py).
package metacritic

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

func (e *Extractor) Name() string { return "metacritic" }

func (e *Extractor) Domains() []string {
	return []string{"metacritic.com", "www.metacritic.com"}
}

var reMetacriticPath = regexp.MustCompile(`/(?:movie|game|tv)/([^/?#]+)/trailers/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMetacriticPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "metacritic"
	if m := reMetacriticPath.FindStringSubmatch(u.Path); m != nil {
		id = m[2]
	}
	apiURL := "https://backend.metacritic.com/videos/metacritic/web?id=" + url.QueryEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Metacritic API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type mcVideo struct {
	Data struct {
		Item struct {
			ID          string  `json:"id"`
			Title       string  `json:"title"`
			Description string  `json:"description"`
			Duration    float64 `json:"duration"`
			Thumbnail   string  `json:"thumbnail"`
			StreamURL   string  `json:"streamUrl"`
		} `json:"item"`
	} `json:"data"`
}

// ParseVideoJSON разбирает JSON трейлера Metacritic.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var v mcVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Metacritic: %w", err)
	}
	it := v.Data.Item
	if it.StreamURL == "" {
		return nil, fmt.Errorf("поток Metacritic %s не найден", id)
	}
	if it.ID != "" {
		id = it.ID
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       it.Title,
		Description: it.Description,
		Duration:    it.Duration,
		Thumbnail:   it.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "metacritic",
		Formats: []model.Format{{
			ID:       "metacritic-hls",
			URL:      it.StreamURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

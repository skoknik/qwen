// Package adultswim — экстрактор Adult Swim adultswim.com (1-to-1 аналог yt_dlp/extractor/adultswim.py).
package adultswim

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

func (e *Extractor) Name() string { return "adultswim" }

func (e *Extractor) Domains() []string {
	return []string{"adultswim.com", "www.adultswim.com"}
}

var reASPath = regexp.MustCompile(`/videos/([^/]+)/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reASPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reASPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь путь AdultSwim из %s", u)
	}
	id := m[2]
	apiURL := "https://www.adultswim.com/api/shows/v1/videos/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("AdultSwim API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type asVideo struct {
	Data struct {
		Video struct {
			ID          string  `json:"id"`
			Title       string  `json:"title"`
			Description string  `json:"description"`
			Duration    float64 `json:"duration"`
			Poster      string  `json:"poster"`
			Streams     struct {
				HLS string `json:"hls"`
			} `json:"streams"`
		} `json:"video"`
	} `json:"data"`
}

// ParseVideoJSON разбирает JSON Adult Swim API.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var v asVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON AdultSwim: %w", err)
	}
	vid := v.Data.Video
	if vid.Streams.HLS == "" {
		return nil, fmt.Errorf("поток AdultSwim %s не найден", id)
	}
	if vid.ID != "" {
		id = vid.ID
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       vid.Title,
		Description: vid.Description,
		Duration:    vid.Duration,
		Thumbnail:   vid.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "adultswim",
		Formats: []model.Format{{
			ID:       "as-hls",
			URL:      vid.Streams.HLS,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

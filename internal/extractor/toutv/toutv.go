// Package toutv — экстрактор ICI TOU.TV ici.tou.tv (1-to-1 аналог yt_dlp/extractor/toutv.py).
package toutv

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

func (e *Extractor) Name() string { return "toutv" }

func (e *Extractor) Domains() []string {
	return []string{"ici.tou.tv", "tou.tv"}
}

var reTouTVPath = regexp.MustCompile(`/([a-zA-Z0-9_-]+)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTouTVPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "toutv"
	if m := reTouTVPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1] + "/" + m[2]
	}
	apiURL := "https://services.radio-canada.ca/ott/catalog/v2/toutv/show/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("TOU.TV API: %w", err)
	}
	return ParseEpisodeJSON(raw, id, u.String())
}

type touTVEpisode struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"imageUrl"`
	StreamURL   string  `json:"streamUrl"`
}

// ParseEpisodeJSON разбирает JSON эпизода ICI TOU.TV.
func ParseEpisodeJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var ep touTVEpisode
	if err := json.Unmarshal(data, &ep); err != nil {
		return nil, fmt.Errorf("разбор JSON TOU.TV: %w", err)
	}
	if ep.StreamURL == "" {
		return nil, fmt.Errorf("поток TOU.TV %s не найден", id)
	}
	if ep.ID != "" {
		id = ep.ID
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       ep.Title,
		Description: ep.Description,
		Duration:    ep.Duration,
		Thumbnail:   ep.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "toutv",
		Formats: []model.Format{{
			ID:       "toutv-hls",
			URL:      ep.StreamURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

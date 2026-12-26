// Package funk — экстрактор funk funk.net (1-to-1 аналог yt_dlp/extractor/funk.py).
package funk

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

func (e *Extractor) Name() string { return "funk" }

func (e *Extractor) Domains() []string {
	return []string{"funk.net", "www.funk.net"}
}

var reFunkID = regexp.MustCompile(`/(?:channel|playlist)/[^/?#]+/[^/?#]+-(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reFunkID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "funk"
	if m := reFunkID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := "https://www.funk.net/api/v4.0/videos/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("funk API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type funkVideo struct {
	EntityID    string  `json:"entityId"`
	Title       string  `json:"title"`
	Description string  `json:"shortDescription"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"imageUrlLandscape"`
	StreamURL   string  `json:"streamUrl"`
}

// ParseVideoJSON разбирает JSON видео funk.net.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var v funkVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON funk: %w", err)
	}
	if v.StreamURL == "" {
		return nil, fmt.Errorf("поток funk %s не найден", id)
	}
	if v.EntityID != "" {
		id = v.EntityID
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "funk",
		Formats: []model.Format{{
			ID:       "funk-hls",
			URL:      v.StreamURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

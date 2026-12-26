// Package fifa — экстрактор FIFA+ plus.fifa.com / fifa.com (1-to-1 аналог yt_dlp/extractor/fifa.py).
package fifa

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

func (e *Extractor) Name() string { return "fifa" }

func (e *Extractor) Domains() []string {
	return []string{"plus.fifa.com", "www.fifa.com", "fifa.com"}
}

var reFIFAID = regexp.MustCompile(`/watch/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reFIFAID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reFIFAID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID FIFA+ из %s", u)
	}
	id := m[1]
	apiURL := "https://www.plus.fifa.com/flux-capacitor/api/v1/video/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("FIFA+ API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type fifaVideo struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Duration    int    `json:"duration"`
	Thumbnail   string `json:"thumbnailUrl"`
	StreamURL   string `json:"streamUrl"`
}

// ParseVideoJSON разбирает JSON FIFA+ video API.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var v fifaVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON FIFA+: %w", err)
	}
	if v.StreamURL == "" {
		return nil, fmt.Errorf("поток FIFA+ %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    float64(v.Duration),
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "fifa",
		Formats: []model.Format{{
			ID:       "fifa-hls",
			URL:      v.StreamURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

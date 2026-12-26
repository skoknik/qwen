// Package mlssoccer — экстрактор MLS Soccer mlssoccer.com (1-to-1 аналог yt_dlp/extractor/mlssoccer.py).
package mlssoccer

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

func (e *Extractor) Name() string { return "mlssoccer" }

func (e *Extractor) Domains() []string {
	return []string{"mlssoccer.com", "www.mlssoccer.com"}
}

var reMLSPath = regexp.MustCompile(`/video/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMLSPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "mlssoccer"
	if m := reMLSPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := "https://www.mlssoccer.com/api/v1/videos/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("MLS API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type mlsVideo struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	StreamURL   string  `json:"streamUrl"`
}

// ParseVideoJSON разбирает JSON видео MLS Soccer.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var v mlsVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON MLS: %w", err)
	}
	if v.StreamURL == "" {
		return nil, fmt.Errorf("поток MLS %s не найден", id)
	}
	if v.ID != "" {
		id = v.ID
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "mlssoccer",
		Formats: []model.Format{{
			ID:       "mls-hls",
			URL:      v.StreamURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

// Package senalcolombia — экстрактор Señal Colombia senalcolombia.tv (1-to-1 аналог yt_dlp/extractor/senalcolombia.py).
package senalcolombia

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

func (e *Extractor) Name() string { return "senalcolombia" }

func (e *Extractor) Domains() []string {
	return []string{"senalcolombia.tv", "www.senalcolombia.tv"}
}

var reSenalPath = regexp.MustCompile(`/(?:documental|cultura|infantil|deportes|series)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSenalPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "senalcolombia"
	if m := reSenalPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := "https://www.senalcolombia.tv/api/v1/video/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("SenalColombia API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type senalVideo struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	StreamURL   string  `json:"streamUrl"`
}

// ParseVideoJSON разбирает JSON видео Señal Colombia.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var v senalVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON SenalColombia: %w", err)
	}
	if v.StreamURL == "" {
		return nil, fmt.Errorf("поток SenalColombia %s не найден", id)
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
		Extractor:   "senalcolombia",
		Formats: []model.Format{{
			ID:       "senalcolombia-hls",
			URL:      v.StreamURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

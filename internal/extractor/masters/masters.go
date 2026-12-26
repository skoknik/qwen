// Package masters — экстрактор The Masters masters.com (1-to-1 аналог yt_dlp/extractor/masters.py).
package masters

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

func (e *Extractor) Name() string { return "masters" }

func (e *Extractor) Domains() []string {
	return []string{"masters.com", "www.masters.com"}
}

var reMastersID = regexp.MustCompile(`/watch/[^/?#]+/([a-zA-Z0-9_-]+)\.html|/video/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMastersID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "masters"
	if m := reMastersID.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	apiURL := "https://www.masters.com/en_US/cms/feeds/video/" + url.PathEscape(id) + ".json"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Masters API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type mastersVideo struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"poster"`
	HLS         string  `json:"hls"`
}

// ParseVideoJSON разбирает JSON видео The Masters.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var v mastersVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Masters: %w", err)
	}
	if v.HLS == "" {
		return nil, fmt.Errorf("поток Masters %s не найден", id)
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
		Extractor:   "masters",
		Formats: []model.Format{{
			ID:       "masters-hls",
			URL:      v.HLS,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

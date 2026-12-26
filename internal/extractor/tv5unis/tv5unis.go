// Package tv5unis — экстрактор TV5Unis tv5unis.ca (1-to-1 аналог yt_dlp/extractor/tv5unis.py).
package tv5unis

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

func (e *Extractor) Name() string { return "tv5unis" }

func (e *Extractor) Domains() []string {
	return []string{"tv5unis.ca", "www.tv5unis.ca"}
}

var reTV5UnisPath = regexp.MustCompile(`/videos/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTV5UnisPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "tv5unis"
	if m := reTV5UnisPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := "https://api.tv5unis.ca/v1/videos/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("TV5Unis API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type tv5UnisVideo struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"synopsis"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hlsUrl"`
}

// ParseVideoJSON разбирает JSON видео TV5Unis.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var v tv5UnisVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON TV5Unis: %w", err)
	}
	if v.HLSURL == "" {
		return nil, fmt.Errorf("поток TV5Unis %s не найден", id)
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
		Extractor:   "tv5unis",
		Formats: []model.Format{{
			ID:       "tv5unis-hls",
			URL:      v.HLSURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

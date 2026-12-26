// Package nascar — экстрактор NASCAR nascar.com (1-to-1 аналог yt_dlp/extractor/nascar.py).
package nascar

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

func (e *Extractor) Name() string { return "nascar" }

func (e *Extractor) Domains() []string {
	return []string{"nascar.com", "www.nascar.com"}
}

var reNascarPath = regexp.MustCompile(`/videos/franchise/[^/?#]+/([a-zA-Z0-9_-]+)|/video/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNascarPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "nascar"
	if m := reNascarPath.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	apiURL := "https://www.nascar.com/wp-json/nascar/v1/video/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("NASCAR API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type nascarVideo struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hlsUrl"`
}

// ParseVideoJSON разбирает JSON видео NASCAR.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var v nascarVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON NASCAR: %w", err)
	}
	if v.HLSURL == "" {
		return nil, fmt.Errorf("поток NASCAR %s не найден", id)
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
		Extractor:   "nascar",
		Formats: []model.Format{{
			ID:       "nascar-hls",
			URL:      v.HLSURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

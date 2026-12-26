// Package nrl — экстрактор NRL nrl.com (1-to-1 аналог yt_dlp/extractor/nrl.py).
package nrl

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

func (e *Extractor) Name() string { return "nrl" }

func (e *Extractor) Domains() []string {
	return []string{"nrl.com", "www.nrl.com"}
}

var reNRLPath = regexp.MustCompile(`/tv/[^/?#]+/([a-zA-Z0-9_-]+)|/news/\d{4}/\d{2}/\d{2}/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNRLPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "nrl"
	if m := reNRLPath.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	apiURL := "https://www.nrl.com/api/video/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("NRL API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type nrlVideo struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hlsUrl"`
}

// ParseVideoJSON разбирает JSON видео NRL TV.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var v nrlVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON NRL: %w", err)
	}
	if v.HLSURL == "" {
		return nil, fmt.Errorf("поток NRL %s не найден", id)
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
		Extractor:   "nrl",
		Formats: []model.Format{{
			ID:       "nrl-hls",
			URL:      v.HLSURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

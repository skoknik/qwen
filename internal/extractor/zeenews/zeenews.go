// Package zeenews — экстрактор Zee News zeenews.india.com (1-to-1 аналог yt_dlp/extractor/zeenews.py).
package zeenews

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

func (e *Extractor) Name() string { return "zeenews" }

func (e *Extractor) Domains() []string {
	return []string{"zeenews.india.com", "www.zeenews.india.com"}
}

var reZeeNewsID = regexp.MustCompile(`/video/[^/?#]+-(\d+)\.html`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reZeeNewsID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "zeenews"
	if m := reZeeNewsID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := "https://zeenews.india.com/api/video/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("ZeeNews API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type zeeVideo struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hlsUrl"`
}

// ParseVideoJSON разбирает JSON видео Zee News.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var v zeeVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON ZeeNews: %w", err)
	}
	if v.HLSURL == "" {
		return nil, fmt.Errorf("поток ZeeNews %s не найден", id)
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
		Extractor:   "zeenews",
		Formats: []model.Format{{
			ID:       "zeenews-hls",
			URL:      v.HLSURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}

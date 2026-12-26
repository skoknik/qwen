// Package nhl — экстрактор NHL nhl.com/video (1-to-1 аналог yt_dlp/extractor/nhl.py).
package nhl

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

func (e *Extractor) Name() string { return "nhl" }

func (e *Extractor) Domains() []string {
	return []string{"nhl.com", "www.nhl.com"}
}

var reNHLID = regexp.MustCompile(`/video/[^/]*?(\d{6,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNHLID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reNHLID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID NHL из %s", u)
	}
	id := m[1]
	apiURL := "https://forge-dapi.d3.nhle.com/v2/content/en-us/videos/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("NHL Forge API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type nhlVideo struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Fields      struct {
		Duration    int    `json:"duration"`
		BrightcoveID string `json:"brightcoveId"`
		HLSURL      string `json:"hlsUrl"`
	} `json:"fields"`
}

// ParseVideoJSON разбирает JSON NHL Forge DAPI.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var v nhlVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON NHL: %w", err)
	}
	stream := v.Fields.HLSURL
	if stream == "" && v.Fields.BrightcoveID != "" {
		stream = "https://edge.api.brightcove.com/playback/v1/accounts/6415718365001/videos/" + v.Fields.BrightcoveID
	}
	if stream == "" {
		return nil, fmt.Errorf("потоки NHL %s не найдены", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    float64(v.Fields.Duration),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "nhl",
		Formats: []model.Format{{
			ID:       "nhl-hls",
			URL:      stream,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

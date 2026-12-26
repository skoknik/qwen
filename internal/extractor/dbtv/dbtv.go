// Package dbtv — экстрактор Dagbladet TV (Норвегия) dagbladet.no/video (1-to-1 аналог yt_dlp/extractor/dbtv.py).
package dbtv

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

func (e *Extractor) Name() string { return "dbtv" }

func (e *Extractor) Domains() []string {
	return []string{"dagbladet.no", "www.dagbladet.no", "dbtv.no"}
}

var reDBTVPath = regexp.MustCompile(`/video/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDBTVPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "dbtv"
	if m := reDBTVPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://api.dagbladet.no/video/v1/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("DBTV: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type dbtvVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	HLSURL      string  `json:"hlsUrl"`
}

// ParseVideoJSON разбирает JSON-ответ API Dagbladet TV.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v dbtvVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON DBTV: %w", err)
	}
	if v.HLSURL == "" {
		return nil, fmt.Errorf("HLS-поток DBTV %s не найден", id)
	}
	title := v.Title
	if title == "" {
		title = "Dagbladet TV " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "dbtv",
		Formats: []model.Format{{
			ID:       "dbtv-hls",
			URL:      v.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

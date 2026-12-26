// Package tvopengr — экстрактор OPEN TV (Греция) tvopen.gr (1-to-1 аналог yt_dlp/extractor/tvopengr.py).
package tvopengr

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

func (e *Extractor) Name() string { return "tvopengr" }

func (e *Extractor) Domains() []string {
	return []string{"tvopen.gr", "www.tvopen.gr", "ethnos.gr"}
}

var reOpenGRPath = regexp.MustCompile(`/watch/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reOpenGRPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "tvopengr"
	if m := reOpenGRPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.tvopen.gr/api/watch/%s.json", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("TVOpenGR: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type openGRVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	HLS         string  `json:"hls"`
}

// ParseVideoJSON разбирает JSON-метаданные OPEN TV Greece.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v openGRVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON TVOpenGR: %w", err)
	}
	if v.HLS == "" {
		return nil, fmt.Errorf("потоки TVOpenGR %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "OPEN TV " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "tvopengr",
		Formats: []model.Format{
			{
				ID:       "opengr-hls",
				URL:      v.HLS,
				Ext:      "m3u8",
				Protocol: "m3u8_native",
				HasVideo: true,
				HasAudio: true,
				Quality:  11080,
			},
		},
	}, nil
}

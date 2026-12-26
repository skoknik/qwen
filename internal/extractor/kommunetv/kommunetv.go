// Package kommunetv — экстрактор Kommune-TV (Норвегия) kommune-tv.no (1-to-1 аналог yt_dlp/extractor/kommunetv.py).
package kommunetv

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

func (e *Extractor) Name() string { return "kommunetv" }

func (e *Extractor) Domains() []string {
	return []string{"kommune-tv.no", "www.kommune-tv.no"}
}

var reKommunePath = regexp.MustCompile(`/archive/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reKommunePath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "kommunetv"
	if m := reKommunePath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://kommune-tv.no/api/archive/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("KommuneTV: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type ktVideo struct {
	Title       string  `json:"title"`
	Municipality string `json:"municipality"`
	Duration    float64 `json:"duration"`
	HLS         string  `json:"hls"`
	MP4         string  `json:"mp4"`
}

// ParseVideoJSON разбирает JSON-метаданные заседания Kommune-TV.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v ktVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON KommuneTV: %w", err)
	}
	var formats []model.Format
	if v.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "kt-hls",
			URL:      v.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if v.MP4 != "" {
		formats = append(formats, model.Format{
			ID:       "kt-mp4",
			URL:      v.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки KommuneTV %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "Kommune-TV " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   v.Municipality,
		Duration:   v.Duration,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "kommunetv",
		Formats:    formats,
	}, nil
}

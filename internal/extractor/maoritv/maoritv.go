// Package maoritv — экстрактор Whakaata Māori / Māori Television maoritelevision.com / maoriplus.co.nz (1-to-1 аналог yt_dlp/extractor/maoritv.py).
package maoritv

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

func (e *Extractor) Name() string { return "maoritv" }

func (e *Extractor) Domains() []string {
	return []string{"maoritelevision.com", "www.maoritelevision.com", "maoriplus.co.nz", "www.maoriplus.co.nz"}
}

var reMaoriPath = regexp.MustCompile(`/(?:shows|movies|videos|episode)/([a-z0-9-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMaoriPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "maoritv"
	if m := reMaoriPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.maoriplus.co.nz/api/v1/videos/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("MaoriTV: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type maoriVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	HLS         string  `json:"hls"`
	DASH        string  `json:"dash"`
}

// ParseVideoJSON разбирает JSON-метаданные Māori+.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v maoriVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON MaoriTV: %w", err)
	}
	var formats []model.Format
	if v.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "maoritv-hls",
			URL:      v.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if v.DASH != "" {
		formats = append(formats, model.Format{
			ID:       "maoritv-dash",
			URL:      v.DASH,
			Ext:      "mpd",
			Protocol: "http_dash_segments",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки MaoriTV %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "Māori TV " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "maoritv",
		Formats:     formats,
	}, nil
}

// Package cinemax — экстрактор Cinemax cinemax.com (1-to-1 аналог yt_dlp/extractor/cinemax.py).
package cinemax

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

func (e *Extractor) Name() string { return "cinemax" }

func (e *Extractor) Domains() []string {
	return []string{"cinemax.com", "www.cinemax.com"}
}

var reCMXPath = regexp.MustCompile(`/video/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCMXPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reCMXPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Cinemax из %s", u)
	}
	id := m[1]
	apiURL := "https://www.cinemax.com/api/video/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Cinemax API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type cmxResp struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"summary"`
	Duration    float64 `json:"duration"`
	HLS         string  `json:"hlsUrl"`
}

// ParseVideoJSON разбирает JSON видео Cinemax.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp cmxResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Cinemax: %w", err)
	}
	id := resp.ID
	if id == "" {
		id = fallbackID
	}
	if resp.HLS == "" {
		return nil, fmt.Errorf("поток Cinemax %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.Description,
		Duration:    resp.Duration,
		Uploader:    "Cinemax",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "cinemax",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      resp.HLS,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

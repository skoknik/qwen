// Package ctvnews — экстрактор CTV News ctvnews.ca (1-to-1 аналог yt_dlp/extractor/ctvnews.py).
package ctvnews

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

func (e *Extractor) Name() string { return "ctvnews" }

func (e *Extractor) Domains() []string {
	return []string{"ctvnews.ca", "www.ctvnews.ca", "toronto.ctvnews.ca", "bc.ctvnews.ca"}
}

var reCTVClipID = regexp.MustCompile(`(?:clipId=|/video\?clipId=)(\d+)|1\.(\d{6,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCTVClipID.MatchString(u.String())
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reCTVClipID.FindStringSubmatch(u.String())
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID CTV News из %s", u)
	}
	id := m[1]
	if id == "" {
		id = m[2]
	}
	apiURL := "https://capi.9c9media.com/destinations/ctvnews_web/platforms/desktop/contents/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("CTV News API: %w", err)
	}
	return ParseContentJSON(raw, id, u.String())
}

type ctvResp struct {
	ID       json.Number `json:"Id"`
	Name     string      `json:"Name"`
	Desc     string      `json:"Desc"`
	Duration float64     `json:"Duration"`
	HLSURL   string      `json:"ManifestUrl"`
}

// ParseContentJSON разбирает JSON контента Bell Media / CTV News.
func ParseContentJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp ctvResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON CTV News: %w", err)
	}
	id := resp.ID.String()
	if id == "" {
		id = fallbackID
	}
	hls := resp.HLSURL
	if hls == "" {
		hls = fmt.Sprintf("https://capi.9c9media.com/destinations/ctvnews_web/platforms/desktop/contents/%s/contentPackages/%s/manifest.m3u8", id, id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       resp.Name,
		Description: resp.Desc,
		Duration:    resp.Duration,
		Uploader:    "CTV News",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "ctvnews",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      hls,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

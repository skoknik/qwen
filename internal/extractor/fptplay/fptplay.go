// Package fptplay — экстрактор FPT Play fptplay.vn (1-to-1 аналог yt_dlp/extractor/fptplay.py).
package fptplay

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

func (e *Extractor) Name() string { return "fptplay" }

func (e *Extractor) Domains() []string {
	return []string{"fptplay.vn", "www.fptplay.vn"}
}

var reFptPlayPath = regexp.MustCompile(`/xem-video/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reFptPlayPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "fptplay"
	if m := reFptPlayPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://api.fptplay.net/api/v7.1_w/vod/detail/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("FPTPlay: %w", err)
	}
	return ParseVODJSON(raw, id, u.String())
}

type fptVod struct {
	Data struct {
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"duration"`
		Thumb       string  `json:"thumb"`
		StreamURL   string  `json:"url"`
	} `json:"data"`
}

// ParseVODJSON разбирает JSON-ответ VOD API FPT Play.
func ParseVODJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v fptVod
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON FPTPlay: %w", err)
	}
	if v.Data.StreamURL == "" {
		return nil, fmt.Errorf("поток FPTPlay %s не найден", id)
	}
	title := v.Data.Title
	if title == "" {
		title = "FPT Play " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Data.Description,
		Duration:    v.Data.Duration,
		Thumbnail:   v.Data.Thumb,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "fptplay",
		Formats: []model.Format{{
			ID:       "fptplay-hls",
			URL:      v.Data.StreamURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

// Package viously — экстрактор Viously viously.com (1-to-1 аналог yt_dlp/extractor/viously.py).
package viously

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

func (e *Extractor) Name() string { return "viously" }

func (e *Extractor) Domains() []string {
	return []string{"viously.com", "www.viously.com"}
}

var reViouslyID = regexp.MustCompile(`/(?:video|export)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reViouslyID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "viously"
	if m := reViouslyID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.viously.com/video/data/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Viously: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type viouslyVideo struct {
	Video struct {
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"duration"`
		Poster      string  `json:"poster"`
		HLSURL      string  `json:"hls"`
		MP4URL      string  `json:"mp4"`
	} `json:"video"`
}

// ParseVideoJSON разбирает JSON-данные видео Viously.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v viouslyVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Viously: %w", err)
	}
	var formats []model.Format
	if v.Video.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "viously-hls",
			URL:      v.Video.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if v.Video.MP4URL != "" {
		formats = append(formats, model.Format{
			ID:       "viously-mp4",
			URL:      v.Video.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Viously %s не найдены", id)
	}
	title := v.Video.Title
	if title == "" {
		title = "Viously " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Video.Description,
		Duration:    v.Video.Duration,
		Thumbnail:   v.Video.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "viously",
		Formats:     formats,
	}, nil
}

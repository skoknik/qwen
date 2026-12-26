// Package volejtv — экстрактор Volej.tv volej.tv (1-to-1 аналог yt_dlp/extractor/volejtv.py).
package volejtv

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

func (e *Extractor) Name() string { return "volejtv" }

func (e *Extractor) Domains() []string {
	return []string{"volej.tv", "www.volej.tv"}
}

var reVolejID = regexp.MustCompile(`/match/(\d+)|/video/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reVolejID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "volejtv"
	if m := reVolejID.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	apiURL := fmt.Sprintf("https://volej.tv/api/v1/matches/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Volej.tv: %w", err)
	}
	return ParseMatchJSON(raw, id, u.String())
}

type volejMatch struct {
	Title       string  `json:"title"`
	Competition string  `json:"competition"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	HLSURL      string  `json:"hls_url"`
	MP4URL      string  `json:"mp4_url"`
}

// ParseMatchJSON разбирает JSON-метаданные матча Volej.tv.
func ParseMatchJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var m volejMatch
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, fmt.Errorf("разбор JSON Volej.tv: %w", err)
	}
	var formats []model.Format
	if m.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "volejtv-hls",
			URL:      m.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if m.MP4URL != "" {
		formats = append(formats, model.Format{
			ID:       "volejtv-mp4",
			URL:      m.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Volej.tv %s не найдены", id)
	}
	title := m.Title
	if title == "" {
		title = "Volej.tv " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: m.Competition,
		Duration:    m.Duration,
		Thumbnail:   m.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "volejtv",
		Formats:     formats,
	}, nil
}

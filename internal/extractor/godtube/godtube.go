// Package godtube — экстрактор GodTube godtube.com (1-to-1 аналог yt_dlp/extractor/godtube.py).
package godtube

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

func (e *Extractor) Name() string { return "godtube" }

func (e *Extractor) Domains() []string {
	return []string{"godtube.com", "www.godtube.com"}
}

var reGodTubeID = regexp.MustCompile(`/watch/\?v=([A-Za-z0-9]+)|/watch/([A-Za-z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	if u.Path == "/watch/" || u.Path == "/watch" {
		return u.Query().Get("v") != ""
	}
	return reGodTubeID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("v")
	if id == "" {
		if m := reGodTubeID.FindStringSubmatch(u.Path); m != nil {
			if m[1] != "" {
				id = m[1]
			} else {
				id = m[2]
			}
		}
	}
	if id == "" {
		id = "godtube"
	}
	apiURL := fmt.Sprintf("https://www.godtube.com/resource/mediaplayer/%s.json", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("GodTube: %w", err)
	}
	return ParseMediaJSON(raw, id, u.String())
}

type gtMedia struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Author      string  `json:"author"`
	Duration    float64 `json:"duration"`
	Image       string  `json:"image"`
	File        string  `json:"file"`
	HLS         string  `json:"hls"`
}

// ParseMediaJSON разбирает JSON-конфигурацию плеера GodTube.
func ParseMediaJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var m gtMedia
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, fmt.Errorf("разбор JSON GodTube: %w", err)
	}
	var formats []model.Format
	if m.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "gt-hls",
			URL:      m.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if m.File != "" {
		formats = append(formats, model.Format{
			ID:       "gt-mp4",
			URL:      m.File,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки GodTube %s не найдены", id)
	}
	title := m.Title
	if title == "" {
		title = "GodTube " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: m.Description,
		Uploader:    m.Author,
		Duration:    m.Duration,
		Thumbnail:   m.Image,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "godtube",
		Formats:     formats,
	}, nil
}

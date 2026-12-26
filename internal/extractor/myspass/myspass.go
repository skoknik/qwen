// Package myspass — экстрактор MySpass myspass.de (1-to-1 аналог yt_dlp/extractor/myspass.py).
package myspass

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

func (e *Extractor) Name() string { return "myspass" }

func (e *Extractor) Domains() []string {
	return []string{"myspass.de", "www.myspass.de"}
}

var reMySpassID = regexp.MustCompile(`/shows/[^/]+/[^/]+/[^/]+/(\d+)/?`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMySpassID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "myspass"
	if m := reMySpassID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.myspass.de/includes/apps/video/getvideometadataxml.php?id=%s&format=json", url.QueryEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("MySpass: %w", err)
	}
	return ParseMetaJSON(raw, id, u.String())
}

type msMeta struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Format      string  `json:"format"`
	Duration    float64 `json:"duration"`
	Image       string  `json:"imagePreview"`
	URLFLV      string  `json:"url_flv"`
	HLS         string  `json:"hls"`
}

// ParseMetaJSON разбирает JSON-метаданные эпизода MySpass.
func ParseMetaJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var m msMeta
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, fmt.Errorf("разбор JSON MySpass: %w", err)
	}
	var formats []model.Format
	if m.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "myspass-hls",
			URL:      m.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if m.URLFLV != "" {
		formats = append(formats, model.Format{
			ID:       "myspass-mp4",
			URL:      m.URLFLV,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки MySpass %s не найдены", id)
	}
	title := m.Title
	if title == "" {
		title = "MySpass " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: m.Description,
		Uploader:    m.Format,
		Duration:    m.Duration,
		Thumbnail:   m.Image,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "myspass",
		Formats:     formats,
	}, nil
}

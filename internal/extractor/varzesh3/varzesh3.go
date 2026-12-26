// Package varzesh3 — экстрактор Varzesh3 (спортивный портал) video.varzesh3.com (1-to-1 аналог yt_dlp/extractor/varzesh3.py).
package varzesh3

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

func (e *Extractor) Name() string { return "varzesh3" }

func (e *Extractor) Domains() []string {
	return []string{"video.varzesh3.com", "varzesh3.com", "www.varzesh3.com"}
}

var reV3Path = regexp.MustCompile(`/video/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reV3Path.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "varzesh3"
	if m := reV3Path.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://video.varzesh3.com/api/v1/video/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Varzesh3: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type v3Video struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	VideoURL    string  `json:"videoUrl"`
	HLSURL      string  `json:"hlsUrl"`
}

// ParseVideoJSON разбирает JSON-метаданные Varzesh3.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v v3Video
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Varzesh3: %w", err)
	}
	var formats []model.Format
	if v.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "v3-hls",
			URL:      v.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if v.VideoURL != "" {
		formats = append(formats, model.Format{
			ID:       "v3-mp4",
			URL:      v.VideoURL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Varzesh3 %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "Varzesh3 " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "varzesh3",
		Formats:     formats,
	}, nil
}

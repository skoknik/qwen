// Package medialaan — экстрактор DPG Media / Medialaan (1-to-1 аналог yt_dlp/extractor/medialaan.py).
package medialaan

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

func (e *Extractor) Name() string { return "medialaan" }

func (e *Extractor) Domains() []string {
	return []string{"medialaan.be", "vtm.be", "hln.be", "7sur7.be"}
}

var reMedialaanID = regexp.MustCompile(`/(?:video|aflevering)/[^/]*~([a-f0-9]+)|/video/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMedialaanID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "medialaan"
	if m := reMedialaanID.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	apiURL := fmt.Sprintf("https://api.medialaan.io/v1/videos/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Medialaan: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type medialaanVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLS         string  `json:"hls"`
	MP4         string  `json:"mp4"`
}

// ParseVideoJSON разбирает JSON-метаданные видео Medialaan / DPG Media.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v medialaanVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Medialaan: %w", err)
	}
	var formats []model.Format
	if v.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "medialaan-hls",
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
			ID:       "medialaan-mp4",
			URL:      v.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Medialaan %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "Medialaan " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "medialaan",
		Formats:     formats,
	}, nil
}

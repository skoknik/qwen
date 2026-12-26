// Package tfo — экстрактор TFO (Канада, Онтарио) tfo.org (1-to-1 аналог yt_dlp/extractor/tfo.py).
package tfo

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

func (e *Extractor) Name() string { return "tfo" }

func (e *Extractor) Domains() []string {
	return []string{"tfo.org", "www.tfo.org", "idello.org"}
}

var reTFOID = regexp.MustCompile(`/(?:video|episode|regarder)/[^/]+/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTFOID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reTFOID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID TFO из %s", u)
	}
	apiURL := "https://www.tfo.org/api/v1/videos/" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("TFO API: %w", err)
	}
	return ParseVideoJSON(raw, m[1], u.String())
}

type tfoVideo struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	PosterURL   string  `json:"poster_url"`
	HLSURL      string  `json:"hls_url"`
}

// ParseVideoJSON разбирает JSON видео TFO API.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var v tfoVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON TFO: %w", err)
	}
	id := v.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.PosterURL,
		Uploader:    "TFO",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "tfo",
	}
	if v.HLSURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: v.HLSURL, ManifestURL: v.HLSURL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки TFO %s не найдены", id)
	}
	return info, nil
}

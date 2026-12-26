// Package museai — экстрактор Muse.ai muse.ai (1-to-1 аналог yt_dlp/extractor/museai.py).
package museai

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

func (e *Extractor) Name() string { return "museai" }

func (e *Extractor) Domains() []string {
	return []string{"muse.ai", "www.muse.ai"}
}

var reMuseID = regexp.MustCompile(`/(?:v|vd|embed)/([a-zA-Z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMuseID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "museai"
	if m := reMuseID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://muse.ai/api/files/videos/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Muse.ai: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type museVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hls_url"`
	MP4URL      string  `json:"mp4_url"`
}

// ParseVideoJSON разбирает JSON-видео Muse.ai.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v museVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Muse.ai: %w", err)
	}
	var formats []model.Format
	if v.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "museai-hls",
			URL:      v.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if v.MP4URL != "" {
		formats = append(formats, model.Format{
			ID:       "museai-mp4",
			URL:      v.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Muse.ai %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "Muse.ai " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "museai",
		Formats:     formats,
	}, nil
}

// Package rtl2 — экстрактор RTLZWEI rtl2.de (1-to-1 аналог yt_dlp/extractor/rtl2.py).
package rtl2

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

func (e *Extractor) Name() string { return "rtl2" }

func (e *Extractor) Domains() []string {
	return []string{"rtl2.de", "www.rtl2.de"}
}

var reRTL2ID = regexp.MustCompile(`/sendungen/[^/]+/(?:video|folge)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRTL2ID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reRTL2ID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID RTL2 из %s", u)
	}
	id := m[1]
	apiURL := "https://www.rtl2.de/api/videos/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("RTL2 API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type rtl2Video struct {
	ID          json.Number `json:"id"`
	Title       string      `json:"title"`
	Description string      `json:"description"`
	Duration    float64     `json:"duration"`
	Image       string      `json:"image"`
	StreamURL   string      `json:"stream_url"`
	HLSURL      string      `json:"hls_url"`
}

// ParseVideoJSON разбирает JSON видео RTLZWEI.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var v rtl2Video
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON RTL2: %w", err)
	}
	id := v.ID.String()
	if id == "" {
		id = fallbackID
	}
	stream := v.HLSURL
	if stream == "" {
		stream = v.StreamURL
	}
	if stream == "" {
		return nil, fmt.Errorf("поток RTL2 %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Image,
		Uploader:    "RTLZWEI",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "rtl2",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      stream,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

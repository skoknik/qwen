// Package hrti — экстрактор HRTi (Хорватское радио и телевидение) hrti.hrt.hr (1-to-1 аналог yt_dlp/extractor/hrti.py).
package hrti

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

func (e *Extractor) Name() string { return "hrti" }

func (e *Extractor) Domains() []string {
	return []string{"hrti.hrt.hr", "hrt.hr", "www.hrt.hr"}
}

var reHRTiPath = regexp.MustCompile(`/(?:video/show|videoteka/show|player)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reHRTiPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "hrti"
	if m := reHRTiPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://api.hrt.hr/api/v1/videos/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("HRTi: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type hrtiVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hls_url"`
}

// ParseVideoJSON разбирает JSON-метаданные видео HRTi.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v hrtiVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON HRTi: %w", err)
	}
	if v.HLSURL == "" {
		return nil, fmt.Errorf("HLS-поток HRTi %s не найден", id)
	}
	title := v.Title
	if title == "" {
		title = "HRTi " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "hrti",
		Formats: []model.Format{{
			ID:       "hrti-hls",
			URL:      v.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

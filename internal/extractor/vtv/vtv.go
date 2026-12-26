// Package vtv — экстрактор VTV (Вьетнам) vtv.vn / vtvgo.vn (1-to-1 аналог yt_dlp/extractor/vtv.py).
package vtv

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

func (e *Extractor) Name() string { return "vtv" }

func (e *Extractor) Domains() []string {
	return []string{"vtv.vn", "www.vtv.vn", "vtvgo.vn", "www.vtvgo.vn"}
}

var reVTVPath = regexp.MustCompile(`/(?:video|xem-video|truyen-hinh)/[a-z0-9-]+-(\d+)\.htm`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reVTVPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "vtv"
	if m := reVTVPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://vtv.vn/api/video/%s.json", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("VTV: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type vtvVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	HLS         string  `json:"hls"`
	MP4         string  `json:"mp4"`
}

// ParseVideoJSON разбирает JSON-метаданные VTV Vietnam.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v vtvVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON VTV: %w", err)
	}
	var formats []model.Format
	if v.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "vtv-hls",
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
			ID:       "vtv-mp4",
			URL:      v.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки VTV %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "VTV " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "vtv",
		Formats:     formats,
	}, nil
}

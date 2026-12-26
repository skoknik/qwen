// Package performgroup — экстрактор Perform Group / Stats Perform (1-to-1 аналог yt_dlp/extractor/performgroup.py).
package performgroup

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

func (e *Extractor) Name() string { return "performgroup" }

func (e *Extractor) Domains() []string {
	return []string{"player.performgroup.com", "performgroup.com"}
}

var rePerformID = regexp.MustCompile(`/eplayer/([a-zA-Z0-9]+)|/video/([a-zA-Z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePerformID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "performgroup"
	if m := rePerformID.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	apiURL := fmt.Sprintf("https://player.performgroup.com/api/v1/vod/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("PerformGroup: %w", err)
	}
	return ParseVODJSON(raw, id, u.String())
}

type performVOD struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	HLSURL      string  `json:"hls_url"`
	MP4URL      string  `json:"mp4_url"`
}

// ParseVODJSON разбирает JSON-метаданные спортивного видео Perform Group.
func ParseVODJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v performVOD
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON PerformGroup: %w", err)
	}
	var formats []model.Format
	if v.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "perform-hls",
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
			ID:       "perform-mp4",
			URL:      v.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки PerformGroup %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "PerformGroup " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "performgroup",
		Formats:     formats,
	}, nil
}

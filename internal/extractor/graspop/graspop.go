// Package graspop — экстрактор Graspop Metal Meeting vod.graspop.be (1-to-1 аналог yt_dlp/extractor/graspop.py).
package graspop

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

func (e *Extractor) Name() string { return "graspop" }

func (e *Extractor) Domains() []string {
	return []string{"vod.graspop.be", "graspop.be"}
}

var reGraspopID = regexp.MustCompile(`/(?:nl|en|fr)/(\d+)/([a-z0-9-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reGraspopID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "graspop"
	if m := reGraspopID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://vod.graspop.be/api/video/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Graspop: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type graspopVideo struct {
	Title       string  `json:"title"`
	Artist      string  `json:"artist"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLS         string  `json:"hls"`
	DASH        string  `json:"dash"`
}

// ParseVideoJSON разбирает JSON-метаданные концертного видео Graspop VOD.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v graspopVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Graspop: %w", err)
	}
	var formats []model.Format
	if v.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "graspop-hls",
			URL:      v.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if v.DASH != "" {
		formats = append(formats, model.Format{
			ID:       "graspop-dash",
			URL:      v.DASH,
			Ext:      "mpd",
			Protocol: "http_dash_segments",
			HasVideo: true,
			HasAudio: true,
			Quality:  11000,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Graspop %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "Graspop " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   v.Artist,
		Duration:   v.Duration,
		Thumbnail:  v.Thumbnail,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "graspop",
		Formats:    formats,
	}, nil
}

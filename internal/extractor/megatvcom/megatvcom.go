// Package megatvcom — экстрактор MEGA TV (Греция) megatv.com (1-to-1 аналог yt_dlp/extractor/megatvcom.py).
package megatvcom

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

func (e *Extractor) Name() string { return "megatvcom" }

func (e *Extractor) Domains() []string {
	return []string{"megatv.com", "www.megatv.com"}
}

var reMegaPath = regexp.MustCompile(`/(?:etvshows|ekpompes|embed|videos)/\d+/([a-z0-9-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMegaPath.MatchString(u.Path) || u.Query().Get("p") != ""
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("p")
	if id == "" {
		if m := reMegaPath.FindStringSubmatch(u.Path); m != nil {
			id = m[1]
		} else {
			id = "megatv"
		}
	}
	apiURL := fmt.Sprintf("https://www.megatv.com/api/v1/video/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("MegaTVCom: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type megaVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	HLS         string  `json:"hls"`
	MP4         string  `json:"mp4"`
}

// ParseVideoJSON разбирает JSON-метаданные видео MEGA TV.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v megaVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON MegaTVCom: %w", err)
	}
	var formats []model.Format
	if v.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "megatv-hls",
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
			ID:       "megatv-mp4",
			URL:      v.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки MegaTVCom %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "MEGA TV " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "megatvcom",
		Formats:     formats,
	}, nil
}

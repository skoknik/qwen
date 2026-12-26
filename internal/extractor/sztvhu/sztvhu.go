// Package sztvhu — экстрактор Szombathelyi Televízió sztv.hu (1-to-1 аналог yt_dlp/extractor/sztvhu.py).
package sztvhu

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

func (e *Extractor) Name() string { return "sztvhu" }

func (e *Extractor) Domains() []string {
	return []string{"sztv.hu", "www.sztv.hu"}
}

var reSztvID = regexp.MustCompile(`/[^/]+/([a-z0-9-]+-(\d+))`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSztvID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "sztvhu"
	if m := reSztvID.FindStringSubmatch(u.Path); m != nil {
		id = m[2]
	}
	apiURL := fmt.Sprintf("https://www.sztv.hu/api/video/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("SztvHu: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type sztvVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	MP4         string  `json:"mp4"`
	HLS         string  `json:"hls"`
}

// ParseVideoJSON разбирает JSON-метаданные видео SZTV.hu.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v sztvVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON SztvHu: %w", err)
	}
	var formats []model.Format
	if v.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "sztv-hls",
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
			ID:       "sztv-mp4",
			URL:      v.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки SztvHu %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "SZTV " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "sztvhu",
		Formats:     formats,
	}, nil
}

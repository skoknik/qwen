// Package tvnoe — экстрактор TV Noe (Чехия) tvnoe.cz (1-to-1 аналог yt_dlp/extractor/tvnoe.py).
package tvnoe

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

func (e *Extractor) Name() string { return "tvnoe" }

func (e *Extractor) Domains() []string {
	return []string{"tvnoe.cz", "www.tvnoe.cz"}
}

var reNoePath = regexp.MustCompile(`/porad/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNoePath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "tvnoe"
	if m := reNoePath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.tvnoe.cz/api/porad/%s.json", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("TVNoe: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type noeVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	HLS         string  `json:"hls"`
	MP4         string  `json:"mp4"`
}

// ParseVideoJSON разбирает JSON-метаданные TV Noe.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v noeVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON TVNoe: %w", err)
	}
	var formats []model.Format
	if v.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "tvnoe-hls",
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
			ID:       "tvnoe-mp4",
			URL:      v.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки TVNoe %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "TV Noe " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "tvnoe",
		Formats:     formats,
	}, nil
}

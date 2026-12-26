// Package telebruxelles — экстрактор BX1 / Télé Bruxelles (Бельгия) bx1.be (1-to-1 аналог yt_dlp/extractor/telebruxelles.py).
package telebruxelles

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

func (e *Extractor) Name() string { return "telebruxelles" }

func (e *Extractor) Domains() []string {
	return []string{"bx1.be", "www.bx1.be", "telebruxelles.be"}
}

var reBX1Path = regexp.MustCompile(`/(?:categories|emissions|news|live)/([a-z0-9-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBX1Path.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "bx1"
	if m := reBX1Path.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://bx1.be/api/video/%s.json", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("TeleBruxelles: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type bx1Video struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	HLS         string  `json:"hls"`
	MP4         string  `json:"mp4"`
}

// ParseVideoJSON разбирает JSON-метаданные BX1 / Télé Bruxelles.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v bx1Video
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON TeleBruxelles: %w", err)
	}
	var formats []model.Format
	if v.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "bx1-hls",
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
			ID:       "bx1-mp4",
			URL:      v.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки TeleBruxelles %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "BX1 " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "telebruxelles",
		Formats:     formats,
	}, nil
}

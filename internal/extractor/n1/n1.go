// Package n1 — экстрактор N1 Info (Балканы) n1info.rs / n1info.hr / n1info.ba / n1info.si (1-to-1 аналог yt_dlp/extractor/n1.py).
package n1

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

func (e *Extractor) Name() string { return "n1" }

func (e *Extractor) Domains() []string {
	return []string{"n1info.rs", "n1info.hr", "n1info.ba", "n1info.si", "rs.n1info.com", "hr.n1info.com"}
}

var reN1Path = regexp.MustCompile(`/(?:video|vesti|vijesti|novice)/([a-z0-9-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reN1Path.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "n1"
	if m := reN1Path.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://%s/api/video/%s", u.Host, url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("N1: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type n1Video struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	HLS         string  `json:"hls"`
	MP4         string  `json:"mp4"`
}

// ParseVideoJSON разбирает JSON-метаданные видео N1 Info.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v n1Video
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON N1: %w", err)
	}
	var formats []model.Format
	if v.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "n1-hls",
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
			ID:       "n1-mp4",
			URL:      v.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки N1 %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "N1 " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "n1",
		Formats:     formats,
	}, nil
}

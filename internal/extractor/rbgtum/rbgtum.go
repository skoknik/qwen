// Package rbgtum — экстрактор TUM-Live (Технический университет Мюнхена) live.rbg.tum.de (1-to-1 аналог yt_dlp/extractor/rbgtum.py).
package rbgtum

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

func (e *Extractor) Name() string { return "rbgtum" }

func (e *Extractor) Domains() []string {
	return []string{"live.rbg.tum.de", "tum.live"}
}

var reTUMPath = regexp.MustCompile(`/w/[^/]+/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTUMPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "rbgtum"
	if m := reTUMPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://live.rbg.tum.de/api/stream/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("RBGTUM: %w", err)
	}
	return ParseStreamJSON(raw, id, u.String())
}

type tumStream struct {
	Name       string  `json:"name"`
	Course     string  `json:"course"`
	Duration   float64 `json:"duration"`
	Combined   string  `json:"combined"`
	Presenter  string  `json:"presenter"`
	Slides     string  `json:"slides"`
}

// ParseStreamJSON разбирает JSON-потоки лекции TUM-Live.
func ParseStreamJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v tumStream
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON RBGTUM: %w", err)
	}
	var formats []model.Format
	if v.Combined != "" {
		formats = append(formats, model.Format{
			ID:       "tum-combined",
			URL:      v.Combined,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if v.Presenter != "" {
		formats = append(formats, model.Format{
			ID:       "tum-presenter",
			URL:      v.Presenter,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if v.Slides != "" {
		formats = append(formats, model.Format{
			ID:       "tum-slides",
			URL:      v.Slides,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: false,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки RBGTUM %s не найдены", id)
	}
	title := v.Name
	if title == "" {
		title = "TUM-Live " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   v.Course,
		Duration:   v.Duration,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "rbgtum",
		Formats:    formats,
	}, nil
}

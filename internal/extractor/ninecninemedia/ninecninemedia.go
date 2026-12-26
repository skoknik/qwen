// Package ninecninemedia — экстрактор Bell Media / 9c9media (1-to-1 аналог yt_dlp/extractor/ninecninemedia.py).
package ninecninemedia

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

func (e *Extractor) Name() string { return "ninecninemedia" }

func (e *Extractor) Domains() []string {
	return []string{"capi.9c9media.com", "9c9media.com"}
}

var re9c9Path = regexp.MustCompile(`/destinations/([^/]+)/platforms/[^/]+/contents/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return re9c9Path.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "9c9media"
	if m := re9c9Path.FindStringSubmatch(u.Path); m != nil {
		id = m[2]
	}
	raw, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("NineCNineMedia: %w", err)
	}
	return ParseContentJSON(raw, id, u.String())
}

type ncmContent struct {
	Name        string  `json:"Name"`
	Desc        string  `json:"Desc"`
	Duration    float64 `json:"Duration"`
	HLS         string  `json:"hls"`
	DASH        string  `json:"dash"`
}

// ParseContentJSON разбирает JSON-метаданные Bell Media 9c9media.
func ParseContentJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var c ncmContent
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		return nil, fmt.Errorf("разбор JSON NineCNineMedia: %w", err)
	}
	var formats []model.Format
	if c.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "9c9-hls",
			URL:      c.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if c.DASH != "" {
		formats = append(formats, model.Format{
			ID:       "9c9-dash",
			URL:      c.DASH,
			Ext:      "mpd",
			Protocol: "http_dash_segments",
			HasVideo: true,
			HasAudio: true,
			Quality:  11000,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки NineCNineMedia %s не найдены", id)
	}
	title := c.Name
	if title == "" {
		title = "9c9media " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: c.Desc,
		Duration:    c.Duration,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "ninecninemedia",
		Formats:     formats,
	}, nil
}

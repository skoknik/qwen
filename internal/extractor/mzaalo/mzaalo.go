// Package mzaalo — экстрактор Mzaalo mzaalo.com (1-to-1 аналог yt_dlp/extractor/mzaalo.py).
package mzaalo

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

func (e *Extractor) Name() string { return "mzaalo" }

func (e *Extractor) Domains() []string {
	return []string{"mzaalo.com", "www.mzaalo.com"}
}

var reMzaaloID = regexp.MustCompile(`/play/(?:movie|episode|video)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMzaaloID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "mzaalo"
	if m := reMzaaloID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://api.mzaalo.com/api/v2/content/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Mzaalo: %w", err)
	}
	return ParseContentJSON(raw, id, u.String())
}

type mzaaloContent struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	HLSURL      string  `json:"hls_url"`
	DASHURL     string  `json:"dash_url"`
}

// ParseContentJSON разбирает JSON-контент Mzaalo.
func ParseContentJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var c mzaaloContent
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		return nil, fmt.Errorf("разбор JSON Mzaalo: %w", err)
	}
	var formats []model.Format
	if c.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "mzaalo-hls",
			URL:      c.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if c.DASHURL != "" {
		formats = append(formats, model.Format{
			ID:       "mzaalo-dash",
			URL:      c.DASHURL,
			Ext:      "mpd",
			Protocol: "http_dash_segments",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Mzaalo %s не найдены", id)
	}
	title := c.Title
	if title == "" {
		title = "Mzaalo " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: c.Description,
		Duration:    c.Duration,
		Thumbnail:   c.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "mzaalo",
		Formats:     formats,
	}, nil
}

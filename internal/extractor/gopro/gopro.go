// Package gopro — экстрактор GoPro Media Library gopro.com (1-to-1 аналог yt_dlp/extractor/gopro.py).
package gopro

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

func (e *Extractor) Name() string { return "gopro" }

func (e *Extractor) Domains() []string {
	return []string{"gopro.com", "www.gopro.com"}
}

var reGoProID = regexp.MustCompile(`/v/([a-zA-Z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reGoProID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reGoProID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID GoPro из %s", u)
	}
	apiURL := "https://api.gopro.com/media/" + m[1] + "/download"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("GoPro API: %w", err)
	}
	return ParseMediaJSON(raw, m[1], u.String())
}

type goProMedia struct {
	ID         string  `json:"id"`
	Title      string  `json:"title"`
	DurationMS float64 `json:"source_duration"`
	Thumbnail  string  `json:"thumbnail_url"`
	Embedded   struct {
		Variations []struct {
			Label  string `json:"label"`
			Type   string `json:"type"`
			Width  int    `json:"width"`
			Height int    `json:"height"`
			URL    string `json:"url"`
		} `json:"variations"`
	} `json:"_embedded"`
}

// ParseMediaJSON разбирает JSON GoPro Media API.
func ParseMediaJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var m goProMedia
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("разбор JSON GoPro: %w", err)
	}
	id := m.ID
	if id == "" {
		id = fallbackID
	}
	title := m.Title
	if title == "" {
		title = "GoPro " + id
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      title,
		Duration:   m.DurationMS / 1000.0,
		Thumbnail:  m.Thumbnail,
		Uploader:   "GoPro",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "gopro",
	}
	for i, v := range m.Embedded.Variations {
		if v.URL == "" {
			continue
		}
		fid := v.Label
		if fid == "" {
			fid = fmt.Sprintf("var-%d", i)
		}
		proto := "https"
		manifest := ""
		if v.Type == "hls" {
			proto = "m3u8"
			manifest = v.URL
		}
		q := v.Height * 10
		if q == 0 {
			q = 10800
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fid, URL: v.URL, ManifestURL: manifest,
			Ext: "mp4", Protocol: proto, Width: v.Width, Height: v.Height,
			HasVideo: true, HasAudio: true, Quality: q,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки GoPro %s не найдены", id)
	}
	return info, nil
}

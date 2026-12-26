// Package ukcolumn — экстрактор UK Column ukcolumn.org (1-to-1 аналог yt_dlp/extractor/ukcolumn.py).
package ukcolumn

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

func (e *Extractor) Name() string { return "ukcolumn" }

func (e *Extractor) Domains() []string {
	return []string{"ukcolumn.org", "www.ukcolumn.org"}
}

var reUKColumnID = regexp.MustCompile(`/video/([^/?#]+)|/ukcolumn-news/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reUKColumnID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "ukcolumn"
	if m := reUKColumnID.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	apiURL := fmt.Sprintf("https://www.ukcolumn.org/api/video/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("UK Column: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type ukColumnPayload struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	StreamURL   string  `json:"stream_url"`
	MP4URL      string  `json:"mp4_url"`
}

// ParseVideoJSON разбирает JSON-ответ UK Column.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var p ukColumnPayload
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		return nil, fmt.Errorf("разбор JSON UK Column: %w", err)
	}
	var formats []model.Format
	if p.StreamURL != "" {
		formats = append(formats, model.Format{
			ID:       "ukcolumn-hls",
			URL:      p.StreamURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if p.MP4URL != "" {
		formats = append(formats, model.Format{
			ID:       "ukcolumn-mp4",
			URL:      p.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки UK Column %s не найдены", id)
	}
	title := p.Title
	if title == "" {
		title = "UK Column " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: p.Description,
		Duration:    p.Duration,
		Thumbnail:   p.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "ukcolumn",
		Formats:     formats,
	}, nil
}

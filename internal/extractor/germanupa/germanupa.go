// Package germanupa — экстрактор German UPA germanupa.de (1-to-1 аналог yt_dlp/extractor/germanupa.py).
package germanupa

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

func (e *Extractor) Name() string { return "germanupa" }

func (e *Extractor) Domains() []string {
	return []string{"germanupa.de", "www.germanupa.de"}
}

var reTalkPath = regexp.MustCompile(`/mediathek/(?:vortrag|video)/([a-z0-9-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTalkPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	slug := "germanupa"
	if m := reTalkPath.FindStringSubmatch(u.Path); m != nil {
		slug = m[1]
	}
	apiURL := fmt.Sprintf("https://germanupa.de/api/mediathek/%s", url.PathEscape(slug))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("GermanUPA: %w", err)
	}
	return ParseTalkJSON(raw, slug, u.String())
}

type upaTalk struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Speaker     string  `json:"speaker"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLS         string  `json:"hls"`
	MP4         string  `json:"mp4"`
}

// ParseTalkJSON разбирает JSON-метаданные доклада German UPA.
func ParseTalkJSON(raw, slug, pageURL string) (*model.VideoInfo, error) {
	var t upaTalk
	if err := json.Unmarshal([]byte(raw), &t); err != nil {
		return nil, fmt.Errorf("разбор JSON GermanUPA: %w", err)
	}
	id := slug
	if t.ID != "" {
		id = t.ID
	}
	var formats []model.Format
	if t.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "upa-hls",
			URL:      t.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if t.MP4 != "" {
		formats = append(formats, model.Format{
			ID:       "upa-mp4",
			URL:      t.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки GermanUPA %s не найдены", id)
	}
	title := t.Title
	if title == "" {
		title = "German UPA " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: t.Description,
		Uploader:    t.Speaker,
		Duration:    t.Duration,
		Thumbnail:   t.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "germanupa",
		Formats:     formats,
	}, nil
}

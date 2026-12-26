// Package blerp — экстрактор Blerp blerp.com (1-to-1 аналог yt_dlp/extractor/blerp.py).
package blerp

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

func (e *Extractor) Name() string { return "blerp" }

func (e *Extractor) Domains() []string {
	return []string{"blerp.com", "www.blerp.com"}
}

var reBiteID = regexp.MustCompile(`/soundbites/([a-z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBiteID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "blerp"
	if m := reBiteID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://blerp.com/api/soundbites/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Blerp: %w", err)
	}
	return ParseSoundbiteJSON(raw, id, u.String())
}

type blerpBite struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	MP3         string  `json:"mp3"`
	MP4         string  `json:"mp4"`
}

// ParseSoundbiteJSON разбирает JSON-метаданные аудиоклипа Blerp.
func ParseSoundbiteJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var b blerpBite
	if err := json.Unmarshal([]byte(raw), &b); err != nil {
		return nil, fmt.Errorf("разбор JSON Blerp: %w", err)
	}
	var formats []model.Format
	if b.MP3 != "" {
		formats = append(formats, model.Format{
			ID:       "blerp-mp3",
			URL:      b.MP3,
			Ext:      "mp3",
			Protocol: "https",
			HasAudio: true,
			Quality:  10192,
		})
	}
	if b.MP4 != "" {
		formats = append(formats, model.Format{
			ID:       "blerp-mp4",
			URL:      b.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasAudio: true,
			Quality:  10128,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("аудиопотоки Blerp %s не найдены", id)
	}
	title := b.Title
	if title == "" {
		title = "Blerp " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: b.Description,
		Duration:    b.Duration,
		Thumbnail:   b.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "blerp",
		Formats:     formats,
	}, nil
}

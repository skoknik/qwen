// Package frontro — экстрактор FrontRow frontrow.co.in (1-to-1 аналог yt_dlp/extractor/frontro.py).
package frontro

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

func (e *Extractor) Name() string { return "frontro" }

func (e *Extractor) Domains() []string {
	return []string{"frontrow.co.in", "www.frontrow.co.in"}
}

var reFrontRoID = regexp.MustCompile(`/course/([a-zA-Z0-9_-]+)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reFrontRoID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "frontro"
	if m := reFrontRoID.FindStringSubmatch(u.Path); m != nil {
		id = m[2]
	}
	apiURL := fmt.Sprintf("https://api.frontrow.co.in/v1/lessons/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("FrontRow: %w", err)
	}
	return ParseLessonJSON(raw, id, u.String())
}

type frontRoLesson struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hls_url"`
	MP4URL      string  `json:"mp4_url"`
}

// ParseLessonJSON разбирает JSON-урок FrontRow.
func ParseLessonJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var l frontRoLesson
	if err := json.Unmarshal([]byte(raw), &l); err != nil {
		return nil, fmt.Errorf("разбор JSON FrontRow: %w", err)
	}
	var formats []model.Format
	if l.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "frontro-hls",
			URL:      l.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if l.MP4URL != "" {
		formats = append(formats, model.Format{
			ID:       "frontro-mp4",
			URL:      l.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки FrontRow %s не найдены", id)
	}
	title := l.Title
	if title == "" {
		title = "FrontRow " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: l.Description,
		Duration:    l.Duration,
		Thumbnail:   l.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "frontro",
		Formats:     formats,
	}, nil
}

// Package restudy — экстрактор Restudy restudy.dk (1-to-1 аналог yt_dlp/extractor/restudy.py).
package restudy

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

func (e *Extractor) Name() string { return "restudy" }

func (e *Extractor) Domains() []string {
	return []string{"restudy.dk", "www.restudy.dk"}
}

var reRestudyID = regexp.MustCompile(`/video/[^/]+/id/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRestudyID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "restudy"
	if m := reRestudyID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.restudy.dk/api/video/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Restudy: %w", err)
	}
	return ParseLessonJSON(raw, id, u.String())
}

type restudyLesson struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLS         string  `json:"hls"`
	MP4         string  `json:"mp4"`
}

// ParseLessonJSON разбирает JSON-метаданные видеоурока Restudy.
func ParseLessonJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var l restudyLesson
	if err := json.Unmarshal([]byte(raw), &l); err != nil {
		return nil, fmt.Errorf("разбор JSON Restudy: %w", err)
	}
	var formats []model.Format
	if l.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "restudy-hls",
			URL:      l.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if l.MP4 != "" {
		formats = append(formats, model.Format{
			ID:       "restudy-mp4",
			URL:      l.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Restudy %s не найдены", id)
	}
	title := l.Title
	if title == "" {
		title = "Restudy " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: l.Description,
		Duration:    l.Duration,
		Thumbnail:   l.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "restudy",
		Formats:     formats,
	}, nil
}

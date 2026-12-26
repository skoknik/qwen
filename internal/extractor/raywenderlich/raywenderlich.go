// Package raywenderlich — экстрактор Kodeco / raywenderlich.com (курсы разработки) kodeco.com / raywenderlich.com (1-to-1 аналог yt_dlp/extractor/raywenderlich.py).
package raywenderlich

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

func (e *Extractor) Name() string { return "raywenderlich" }

func (e *Extractor) Domains() []string {
	return []string{"raywenderlich.com", "www.raywenderlich.com", "kodeco.com", "www.kodeco.com"}
}

var reRWPath = regexp.MustCompile(`/\d+-[a-z0-9-]+/lessons/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRWPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "raywenderlich"
	if m := reRWPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.kodeco.com/api/v1/lessons/%s.json", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("RayWenderlich: %w", err)
	}
	return ParseLessonJSON(raw, id, u.String())
}

type rwLesson struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	HLS         string  `json:"hls"`
	MP4         string  `json:"mp4"`
}

// ParseLessonJSON разбирает JSON-метаданные урока Kodeco / raywenderlich.
func ParseLessonJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v rwLesson
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON RayWenderlich: %w", err)
	}
	var formats []model.Format
	if v.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "rw-hls",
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
			ID:       "rw-mp4",
			URL:      v.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки RayWenderlich %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "Kodeco Lesson " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "raywenderlich",
		Formats:     formats,
	}, nil
}

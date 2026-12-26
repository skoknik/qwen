// Package kelbyone — экстрактор KelbyOne (курсы по фотографии и дизайну) members.kelbyone.com (1-to-1 аналог yt_dlp/extractor/kelbyone.py).
package kelbyone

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

func (e *Extractor) Name() string { return "kelbyone" }

func (e *Extractor) Domains() []string {
	return []string{"members.kelbyone.com", "kelbyone.com", "www.kelbyone.com"}
}

var reKelbyPath = regexp.MustCompile(`/course/([a-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reKelbyPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "kelbyone"
	if m := reKelbyPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://members.kelbyone.com/api/course/%s.json", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("KelbyOne: %w", err)
	}
	return ParseCourseJSON(raw, id, u.String())
}

type kelbyCourse struct {
	Title       string  `json:"title"`
	Instructor  string  `json:"instructor"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	HLSURL      string  `json:"hlsUrl"`
}

// ParseCourseJSON разбирает JSON-метаданные урока KelbyOne.
func ParseCourseJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v kelbyCourse
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON KelbyOne: %w", err)
	}
	if v.HLSURL == "" {
		return nil, fmt.Errorf("потоки KelbyOne %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "KelbyOne " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Uploader:    v.Instructor,
		Description: v.Description,
		Duration:    v.Duration,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "kelbyone",
		Formats: []model.Format{
			{
				ID:       "kelby-hls",
				URL:      v.HLSURL,
				Ext:      "m3u8",
				Protocol: "m3u8_native",
				HasVideo: true,
				HasAudio: true,
				Quality:  11080,
			},
		},
	}, nil
}

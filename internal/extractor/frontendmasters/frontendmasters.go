// Package frontendmasters — экстрактор Frontend Masters frontendmasters.com (1-to-1 аналог yt_dlp/extractor/frontendmasters.py).
package frontendmasters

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

func (e *Extractor) Name() string { return "frontendmasters" }

func (e *Extractor) Domains() []string {
	return []string{"frontendmasters.com", "www.frontendmasters.com"}
}

var reFMPath = regexp.MustCompile(`/courses/([^/]+)/([^/]+)/?`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reFMPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reFMPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь курс/урок Frontend Masters из %s", u)
	}
	course, lesson := m[1], m[2]
	apiURL := fmt.Sprintf("https://api.frontendmasters.com/v1/kabuki/courses/%s", url.PathEscape(course))
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Frontend Masters API: %w", err)
	}
	return ParseCourseLessonJSON(raw, lesson, u.String())
}

type fmCourse struct {
	Title      string `json:"title"`
	LessonData map[string]struct {
		Slug        string  `json:"slug"`
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"duration"`
		StreamURL   string  `json:"sourceBase"`
		Thumbnail   string  `json:"thumbnail"`
	} `json:"lessonData"`
}

// ParseCourseLessonJSON разбирает JSON курса Frontend Masters и находит урок по slug.
func ParseCourseLessonJSON(data []byte, lessonSlug, pageURL string) (*model.VideoInfo, error) {
	var c fmCourse
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("разбор JSON Frontend Masters: %w", err)
	}
	for _, l := range c.LessonData {
		if l.Slug == lessonSlug || len(c.LessonData) == 1 {
			if l.StreamURL == "" {
				return nil, fmt.Errorf("поток Frontend Masters %s не найден", lessonSlug)
			}
			return &model.VideoInfo{
				ID:          l.Slug,
				Title:       l.Title,
				Description: l.Description,
				Series:      c.Title,
				Duration:    l.Duration,
				Thumbnail:   l.Thumbnail,
				Uploader:    "Frontend Masters",
				URL:         pageURL,
				WebpageURL:  pageURL,
				Extractor:   "frontendmasters",
				Formats: []model.Format{{
					ID:       "hls",
					URL:      l.StreamURL,
					Ext:      "mp4",
					Protocol: "m3u8",
					HasVideo: true,
					HasAudio: true,
					Quality:  11080,
				}},
			}, nil
		}
	}
	return nil, fmt.Errorf("урок Frontend Masters %s не найден", lessonSlug)
}

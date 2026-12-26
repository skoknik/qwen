// Package webofstories — экстрактор Web of Stories (архив интервью) webofstories.com (1-to-1 аналог yt_dlp/extractor/webofstories.py).
package webofstories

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

func (e *Extractor) Name() string { return "webofstories" }

func (e *Extractor) Domains() []string {
	return []string{"webofstories.com", "www.webofstories.com"}
}

var reWoSPath = regexp.MustCompile(`/play/(?:[^/]+/)?(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reWoSPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "webofstories"
	if m := reWoSPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.webofstories.com/api/story/%s.json", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("WebOfStories: %w", err)
	}
	return ParseStoryJSON(raw, id, u.String())
}

type wosStory struct {
	Title       string  `json:"title"`
	Speaker     string  `json:"speaker"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	MP4URL      string  `json:"mp4Url"`
}

// ParseStoryJSON разбирает JSON-метаданные интервью Web of Stories.
func ParseStoryJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v wosStory
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON WebOfStories: %w", err)
	}
	if v.MP4URL == "" {
		return nil, fmt.Errorf("потоки WebOfStories %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "Web of Stories " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Uploader:    v.Speaker,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "webofstories",
		Formats: []model.Format{
			{
				ID:       "wos-mp4",
				URL:      v.MP4URL,
				Ext:      "mp4",
				Protocol: "https",
				HasVideo: true,
				HasAudio: true,
				Quality:  10480,
			},
		},
	}, nil
}

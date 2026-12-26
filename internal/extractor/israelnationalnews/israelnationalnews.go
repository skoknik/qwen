// Package israelnationalnews — экстрактор Israel National News (Arutz Sheva) israelnationalnews.com (1-to-1 аналог yt_dlp/extractor/israelnationalnews.py).
package israelnationalnews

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

func (e *Extractor) Name() string { return "israelnationalnews" }

func (e *Extractor) Domains() []string {
	return []string{"israelnationalnews.com", "www.israelnationalnews.com", "inn.co.il", "www.inn.co.il"}
}

var reINNPath = regexp.MustCompile(`/(?:news|vod|media|radio)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reINNPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "inn"
	if m := reINNPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.israelnationalnews.com/api/media/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("IsraelNationalNews: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type innMedia struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Image       string  `json:"image"`
	VideoURL    string  `json:"videoUrl"`
	AudioURL    string  `json:"audioUrl"`
}

// ParseVideoJSON разбирает JSON-метаданные Israel National News.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var m innMedia
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, fmt.Errorf("разбор JSON IsraelNationalNews: %w", err)
	}
	var formats []model.Format
	if m.VideoURL != "" {
		formats = append(formats, model.Format{
			ID:       "inn-video",
			URL:      m.VideoURL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if m.AudioURL != "" {
		formats = append(formats, model.Format{
			ID:       "inn-audio",
			URL:      m.AudioURL,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  128,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки IsraelNationalNews %s не найдены", id)
	}
	title := m.Title
	if title == "" {
		title = "Israel National News " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: m.Description,
		Duration:    m.Duration,
		Thumbnail:   m.Image,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "israelnationalnews",
		Formats:     formats,
	}, nil
}

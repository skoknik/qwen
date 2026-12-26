// Package prx — экстрактор PRX (Public Radio Exchange) beta.prx.org (1-to-1 аналог yt_dlp/extractor/prx.py).
package prx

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

func (e *Extractor) Name() string { return "prx" }

func (e *Extractor) Domains() []string {
	return []string{"beta.prx.org", "prx.org", "www.prx.org"}
}

var rePRXPath = regexp.MustCompile(`/stories/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePRXPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "prx"
	if m := rePRXPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://cms.prx.org/api/v1/stories/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("PRX: %w", err)
	}
	return ParseStoryJSON(raw, id, u.String())
}

type prxStory struct {
	Title       string  `json:"title"`
	Description string  `json:"shortDescription"`
	Duration    float64 `json:"duration"`
	AudioURL    string  `json:"audioUrl"`
}

// ParseStoryJSON разбирает JSON-метаданные радиопередачи PRX.
func ParseStoryJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var s prxStory
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return nil, fmt.Errorf("разбор JSON PRX: %w", err)
	}
	if s.AudioURL == "" {
		return nil, fmt.Errorf("аудиофайл PRX %s не найден", id)
	}
	title := s.Title
	if title == "" {
		title = "PRX " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: s.Description,
		Duration:    s.Duration,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "prx",
		Formats: []model.Format{{
			ID:       "prx-mp3",
			URL:      s.AudioURL,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  192,
		}},
	}, nil
}

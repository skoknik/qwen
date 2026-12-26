// Package kankanews — экстрактор Kankanews (SMG Шанхай) kankanews.com (1-to-1 аналог yt_dlp/extractor/kankanews.py).
package kankanews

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

func (e *Extractor) Name() string { return "kankanews" }

func (e *Extractor) Domains() []string {
	return []string{"kankanews.com", "www.kankanews.com"}
}

var reKankanPath = regexp.MustCompile(`/detail/([a-zA-Z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reKankanPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "kankanews"
	if m := reKankanPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://api-app.kankanews.com/kankan/v5/detail/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Kankanews: %w", err)
	}
	return ParseDetailJSON(raw, id, u.String())
}

type kankanDetail struct {
	Result struct {
		Title    string  `json:"title"`
		Intro    string  `json:"intro"`
		Duration float64 `json:"duration"`
		TitlePic string  `json:"titlepic"`
		VideoURL string  `json:"videoUrl"`
	} `json:"result"`
}

// ParseDetailJSON разбирает JSON-метаданные новости Kankanews.
func ParseDetailJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var d kankanDetail
	if err := json.Unmarshal([]byte(raw), &d); err != nil {
		return nil, fmt.Errorf("разбор JSON Kankanews: %w", err)
	}
	if d.Result.VideoURL == "" {
		return nil, fmt.Errorf("видеопоток Kankanews %s не найден", id)
	}
	title := d.Result.Title
	if title == "" {
		title = "Kankanews " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: d.Result.Intro,
		Duration:    d.Result.Duration,
		Thumbnail:   d.Result.TitlePic,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "kankanews",
		Formats: []model.Format{{
			ID:       "kankan-mp4",
			URL:      d.Result.VideoURL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}

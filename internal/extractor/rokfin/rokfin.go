// Package rokfin — экстрактор Rokfin rokfin.com (1-to-1 аналог yt_dlp/extractor/rokfin.py).
package rokfin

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

func (e *Extractor) Name() string { return "rokfin" }

func (e *Extractor) Domains() []string {
	return []string{"rokfin.com", "www.rokfin.com"}
}

var reRokfinID = regexp.MustCompile(`/(?:post|stream)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRokfinID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "rokfin"
	if m := reRokfinID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://prod-api-v2.production.rokfin.com/api/v2/public/post/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Rokfin: %w", err)
	}
	return ParsePostJSON(raw, id, u.String())
}

type rokfinPost struct {
	Content struct {
		Title       string  `json:"contentTitle"`
		Description string  `json:"contentDescription"`
		Duration    float64 `json:"duration"`
		Thumbnail   string  `json:"thumbnailUrl1"`
		VideoURL    string  `json:"contentUrl"`
	} `json:"content"`
	Creator struct {
		Username string `json:"username"`
	} `json:"creator"`
}

// ParsePostJSON разбирает JSON-метаданные поста/стрима Rokfin.
func ParsePostJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var p rokfinPost
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		return nil, fmt.Errorf("разбор JSON Rokfin: %w", err)
	}
	if p.Content.VideoURL == "" {
		return nil, fmt.Errorf("потоки Rokfin %s не найдены", id)
	}
	title := p.Content.Title
	if title == "" {
		title = "Rokfin " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: p.Content.Description,
		Uploader:    p.Creator.Username,
		Duration:    p.Content.Duration,
		Thumbnail:   p.Content.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "rokfin",
		Formats: []model.Format{{
			ID:       "rokfin-hls",
			URL:      p.Content.VideoURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

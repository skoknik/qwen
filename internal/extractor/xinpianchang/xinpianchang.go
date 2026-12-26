// Package xinpianchang — экстрактор Xinpianchang xinpianchang.com (1-to-1 аналог yt_dlp/extractor/xinpianchang.py).
package xinpianchang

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

func (e *Extractor) Name() string { return "xinpianchang" }

func (e *Extractor) Domains() []string {
	return []string{"xinpianchang.com", "www.xinpianchang.com"}
}

var reXPCID = regexp.MustCompile(`/a(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reXPCID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "xinpianchang"
	if m := reXPCID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://mod-api.xinpianchang.com/mod/api/v2/media/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Xinpianchang: %w", err)
	}
	return ParseMediaJSON(raw, id, u.String())
}

type xpcMedia struct {
	Data struct {
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"duration"`
		Cover       string  `json:"cover"`
		Resource    struct {
			Progressive []struct {
				URL     string `json:"url"`
				Profile string `json:"profile"`
				Height  int    `json:"height"`
			} `json:"progressive"`
		} `json:"resource"`
	} `json:"data"`
}

// ParseMediaJSON разбирает JSON-ответ медиа API Xinpianchang.
func ParseMediaJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var m xpcMedia
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, fmt.Errorf("разбор JSON Xinpianchang: %w", err)
	}
	var formats []model.Format
	for i, p := range m.Data.Resource.Progressive {
		if p.URL == "" {
			continue
		}
		q := p.Height
		if q == 0 {
			q = 1080 - i*180
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("xpc-%d", i),
			URL:      p.URL,
			Ext:      "mp4",
			Protocol: "https",
			Height:   p.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + q,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Xinpianchang %s не найдены", id)
	}
	title := m.Data.Title
	if title == "" {
		title = "Xinpianchang " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: m.Data.Description,
		Duration:    m.Data.Duration,
		Thumbnail:   m.Data.Cover,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "xinpianchang",
		Formats:     formats,
	}, nil
}

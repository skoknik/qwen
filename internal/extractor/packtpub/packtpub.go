// Package packtpub — экстрактор Packt Publishing (1-to-1 аналог yt_dlp/extractor/packtpub.py).
package packtpub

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

func (e *Extractor) Name() string { return "packtpub" }

func (e *Extractor) Domains() []string {
	return []string{"packtpub.com", "www.packtpub.com", "subscription.packtpub.com"}
}

var rePacktID = regexp.MustCompile(`/video/[^/]+/(\d+)/(\d+)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePacktID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := rePacktID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID PacktPub из %s", u)
	}
	courseID, sectionID, videoID := m[1], m[2], m[3]
	apiURL := fmt.Sprintf("https://services.packtpub.com/products-v1/products/%s/%s/%s", courseID, sectionID, videoID)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("PacktPub API: %w", err)
	}
	return ParseLessonJSON(raw, videoID, u.String())
}

type packtResp struct {
	Data struct {
		ID       string  `json:"id"`
		Title    string  `json:"title"`
		Summary  string  `json:"summary"`
		Duration float64 `json:"duration"`
		Stream   string  `json:"data"`
	} `json:"data"`
}

// ParseLessonJSON разбирает JSON видеоурока PacktPub.
func ParseLessonJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp packtResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON PacktPub: %w", err)
	}
	d := resp.Data
	id := d.ID
	if id == "" {
		id = fallbackID
	}
	if d.Stream == "" {
		return nil, fmt.Errorf("видеопоток PacktPub %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       d.Title,
		Description: d.Summary,
		Duration:    d.Duration,
		Uploader:    "Packt",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "packtpub",
		Formats: []model.Format{{
			ID:       "mp4",
			URL:      d.Stream,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

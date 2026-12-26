// Package historicfilms — экстрактор Historic Films Archive historicfilms.com (1-to-1 аналог yt_dlp/extractor/historicfilms.py).
package historicfilms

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

func (e *Extractor) Name() string { return "historicfilms" }

func (e *Extractor) Domains() []string {
	return []string{"historicfilms.com", "www.historicfilms.com"}
}

var reHFPath = regexp.MustCompile(`/tapes/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reHFPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "historicfilms"
	if m := reHFPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.historicfilms.com/api/tapes/%s.json", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("HistoricFilms: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type hfTape struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	VideoURL    string  `json:"videoUrl"`
}

// ParseVideoJSON разбирает JSON-метаданные киноархива Historic Films.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v hfTape
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON HistoricFilms: %w", err)
	}
	if v.VideoURL == "" {
		return nil, fmt.Errorf("потоки HistoricFilms %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "Historic Films Tape " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "historicfilms",
		Formats: []model.Format{
			{
				ID:       "hf-mp4",
				URL:      v.VideoURL,
				Ext:      "mp4",
				Protocol: "https",
				HasVideo: true,
				HasAudio: true,
				Quality:  10480,
			},
		},
	}, nil
}

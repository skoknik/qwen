// Package urort — экстрактор NRK P3 Urørt (Норвегия) urort.p3.no (1-to-1 аналог yt_dlp/extractor/urort.py).
package urort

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

func (e *Extractor) Name() string { return "urort" }

func (e *Extractor) Domains() []string {
	return []string{"urort.p3.no", "p3.no"}
}

var reUrortPath = regexp.MustCompile(`/artist/([a-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reUrortPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "urort"
	if m := reUrortPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://urort.p3.no/api/artist/%s.json", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Urort: %w", err)
	}
	return ParseTrackJSON(raw, id, u.String())
}

type urortTrack struct {
	Title    string  `json:"title"`
	Artist   string  `json:"artist"`
	Duration float64 `json:"duration"`
	Cover    string  `json:"cover"`
	MP3URL   string  `json:"mp3Url"`
}

// ParseTrackJSON разбирает JSON-метаданные трека NRK P3 Urørt.
func ParseTrackJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v urortTrack
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Urort: %w", err)
	}
	if v.MP3URL == "" {
		return nil, fmt.Errorf("потоки Urort %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "NRK P3 Urørt " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   v.Artist,
		Duration:   v.Duration,
		Thumbnail:  v.Cover,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "urort",
		Formats: []model.Format{
			{
				ID:       "urort-mp3",
				URL:      v.MP3URL,
				Ext:      "mp3",
				Protocol: "https",
				HasVideo: false,
				HasAudio: true,
				Quality:  256,
			},
		},
	}, nil
}

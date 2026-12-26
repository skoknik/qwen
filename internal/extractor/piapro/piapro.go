// Package piapro — экстрактор Piapro (Япония) piapro.jp (1-to-1 аналог yt_dlp/extractor/piapro.py).
package piapro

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

func (e *Extractor) Name() string { return "piapro" }

func (e *Extractor) Domains() []string {
	return []string{"piapro.jp", "www.piapro.jp"}
}

var rePiaproPath = regexp.MustCompile(`/(?:t|content)/([A-Za-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePiaproPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "piapro"
	if m := rePiaproPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://piapro.jp/api/content/%s.json", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Piapro: %w", err)
	}
	return ParseAudioJSON(raw, id, u.String())
}

type piaproTrack struct {
	Title       string  `json:"title"`
	Creator     string  `json:"creator"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	AudioURL    string  `json:"audioUrl"`
}

// ParseAudioJSON разбирает JSON-метаданные аудиозаписи Piapro.
func ParseAudioJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v piaproTrack
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Piapro: %w", err)
	}
	if v.AudioURL == "" {
		return nil, fmt.Errorf("потоки Piapro %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "Piapro " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Uploader:    v.Creator,
		Description: v.Description,
		Duration:    v.Duration,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "piapro",
		Formats: []model.Format{
			{
				ID:       "piapro-mp3",
				URL:      v.AudioURL,
				Ext:      "mp3",
				Protocol: "https",
				HasVideo: false,
				HasAudio: true,
				Quality:  192,
			},
		},
	}, nil
}

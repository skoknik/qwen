// Package oneplace — экстрактор OnePlace oneplace.com (1-to-1 аналог yt_dlp/extractor/oneplace.py).
package oneplace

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

func (e *Extractor) Name() string { return "oneplace" }

func (e *Extractor) Domains() []string {
	return []string{"oneplace.com", "www.oneplace.com"}
}

var reOnePlaceID = regexp.MustCompile(`/ministries/[^/?#]+/listen/[^/?#]+-(\d+)\.html`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reOnePlaceID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "oneplace"
	if m := reOnePlaceID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.oneplace.com/api/broadcasts/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("OnePlace: %w", err)
	}
	return ParseBroadcastJSON(raw, id, u.String())
}

type onePlaceBroadcast struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	AudioURL    string  `json:"audio_url"`
}

// ParseBroadcastJSON разбирает JSON-аудиопередачу OnePlace.
func ParseBroadcastJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var b onePlaceBroadcast
	if err := json.Unmarshal([]byte(raw), &b); err != nil {
		return nil, fmt.Errorf("разбор JSON OnePlace: %w", err)
	}
	if b.AudioURL == "" {
		return nil, fmt.Errorf("аудио OnePlace %s не найдено", id)
	}
	title := b.Title
	if title == "" {
		title = "OnePlace " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: b.Description,
		Duration:    b.Duration,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "oneplace",
		Formats: []model.Format{{
			ID:       "oneplace-mp3",
			URL:      b.AudioURL,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  192,
		}},
	}, nil
}

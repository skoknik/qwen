// Package fox — экстрактор FOX fox.com (1-to-1 аналог yt_dlp/extractor/fox.py).
package fox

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

func (e *Extractor) Name() string { return "fox" }

func (e *Extractor) Domains() []string {
	return []string{"fox.com", "foxsports.com"}
}

var reFoxWatch = regexp.MustCompile(`/watch/([a-f0-9]{16,}|\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reFoxWatch.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reFoxWatch.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID FOX из %s", u)
	}
	id := m[1]
	apiURL := "https://api2.fox.com/v2.0/vodplayer/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, map[string]string{"x-api-key": "cf289e299efdfa39fb6316f259d1de93"})
	if err != nil {
		return nil, fmt.Errorf("FOX VOD API: %w", err)
	}
	return ParseVODPlayer(raw, id, u.String())
}

type foxVOD struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Duration    int    `json:"durationInSeconds"`
	URL         string `json:"url"`
	PlayURL     string `json:"playURL"`
	SeriesName  string `json:"seriesName"`
}

// ParseVODPlayer разбирает JSON-ответ api2.fox.com/v2.0/vodplayer/<id>.
func ParseVODPlayer(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var v foxVOD
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON FOX: %w", err)
	}
	id := v.ID
	if id == "" {
		id = fallbackID
	}
	stream := v.PlayURL
	if stream == "" {
		stream = v.URL
	}
	if stream == "" {
		return nil, fmt.Errorf("поток FOX %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       v.Name,
		Description: v.Description,
		Uploader:    v.SeriesName,
		Duration:    float64(v.Duration),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "fox",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      stream,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

// Package radioradicale — экстрактор Radio Radicale (Италия) radioradicale.it (1-to-1 аналог yt_dlp/extractor/radioradicale.py).
package radioradicale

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

func (e *Extractor) Name() string { return "radioradicale" }

func (e *Extractor) Domains() []string {
	return []string{"radioradicale.it", "www.radioradicale.it"}
}

var reRRPath = regexp.MustCompile(`/scheda/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRRPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "radioradicale"
	if m := reRRPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.radioradicale.it/api/scheda/%s.json", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("RadioRadicale: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type rrItem struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	VideoURL    string  `json:"videoUrl"`
	AudioURL    string  `json:"audioUrl"`
}

// ParseVideoJSON разбирает JSON-метаданные Radio Radicale.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v rrItem
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON RadioRadicale: %w", err)
	}
	var formats []model.Format
	if v.VideoURL != "" {
		formats = append(formats, model.Format{
			ID:       "rr-video",
			URL:      v.VideoURL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if v.AudioURL != "" {
		formats = append(formats, model.Format{
			ID:       "rr-audio",
			URL:      v.AudioURL,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  128,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки RadioRadicale %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "Radio Radicale " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "radioradicale",
		Formats:     formats,
	}, nil
}

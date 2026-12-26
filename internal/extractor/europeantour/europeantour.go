// Package europeantour — экстрактор DP World Tour / European Tour europeantour.com (1-to-1 аналог yt_dlp/extractor/europeantour.py).
package europeantour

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

func (e *Extractor) Name() string { return "europeantour" }

func (e *Extractor) Domains() []string {
	return []string{"europeantour.com", "www.europeantour.com"}
}

var reETPath = regexp.MustCompile(`/video/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reETPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "europeantour"
	if m := reETPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := "https://www.europeantour.com/api/video/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("EuropeanTour API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type etVideo struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	StreamURL   string  `json:"streamUrl"`
}

// ParseVideoJSON разбирает JSON видео DP World Tour / European Tour.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var v etVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON EuropeanTour: %w", err)
	}
	if v.StreamURL == "" {
		return nil, fmt.Errorf("поток EuropeanTour %s не найден", id)
	}
	if v.ID != "" {
		id = v.ID
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "europeantour",
		Formats: []model.Format{{
			ID:       "et-hls",
			URL:      v.StreamURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

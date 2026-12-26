// Package tvanouvelles — экстрактор TVA Nouvelles tvanouvelles.ca (1-to-1 аналог yt_dlp/extractor/tvanouvelles.py).
package tvanouvelles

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

func (e *Extractor) Name() string { return "tvanouvelles" }

func (e *Extractor) Domains() []string {
	return []string{"tvanouvelles.ca", "www.tvanouvelles.ca", "journaldemontreal.com"}
}

var reTVANouvellesID = regexp.MustCompile(`/videos/(\d+)|/\d{4}/\d{2}/\d{2}/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTVANouvellesID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "tvanouvelles"
	if m := reTVANouvellesID.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	apiURL := "https://www.tvanouvelles.ca/api/video/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("TVA Nouvelles API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type tvaVideo struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	StreamURL   string  `json:"streamUrl"`
}

// ParseVideoJSON разбирает JSON видео TVA Nouvelles.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var v tvaVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON TVA Nouvelles: %w", err)
	}
	if v.StreamURL == "" {
		return nil, fmt.Errorf("поток TVA Nouvelles %s не найден", id)
	}
	if v.ID != "" {
		id = v.ID
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "tvanouvelles",
		Formats: []model.Format{{
			ID:       "tvanouvelles-hls",
			URL:      v.StreamURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

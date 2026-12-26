// Package holodex — экстрактор агрегатора VTuber-стримов Holodex holodex.net (1-to-1 аналог yt_dlp/extractor/holodex.py).
package holodex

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

func (e *Extractor) Name() string { return "holodex" }

func (e *Extractor) Domains() []string {
	return []string{"holodex.net", "www.holodex.net"}
}

var reHolodexID = regexp.MustCompile(`/watch/([A-Za-z0-9_-]{11})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reHolodexID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reHolodexID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Holodex из %s", u)
	}
	apiURL := "https://holodex.net/api/v2/videos/" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Holodex API: %w", err)
	}
	return ParseVideoJSON(raw, m[1], u.String())
}

type holodexVideo struct {
	ID       string  `json:"id"`
	Title    string  `json:"title"`
	Duration float64 `json:"duration"`
	Channel  struct {
		Name string `json:"name"`
	} `json:"channel"`
	StreamURL string `json:"stream_url"`
}

// ParseVideoJSON разбирает JSON holodex.net/api/v2/videos/<id>.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var v holodexVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Holodex: %w", err)
	}
	id := v.ID
	if id == "" {
		id = fallbackID
	}
	streamURL := v.StreamURL
	if streamURL == "" {
		streamURL = "https://www.youtube.com/watch?v=" + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      v.Title,
		Uploader:   v.Channel.Name,
		Duration:   v.Duration,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "holodex",
		Formats: []model.Format{{
			ID: "source", URL: streamURL,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10800,
		}},
	}, nil
}

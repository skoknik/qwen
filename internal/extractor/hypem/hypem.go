// Package hypem — экстрактор Hype Machine hypem.com (1-to-1 аналог yt_dlp/extractor/hypem.py).
package hypem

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

func (e *Extractor) Name() string { return "hypem" }

func (e *Extractor) Domains() []string {
	return []string{"hypem.com", "www.hypem.com"}
}

var reHypemID = regexp.MustCompile(`/track/([0-9a-zA-Z]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reHypemID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reHypemID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Hype Machine из %s", u)
	}
	id := m[1]
	apiURL := "https://hypem.com/serve/source/" + id + "/key"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Hype Machine API: %w", err)
	}
	return ParseSourceJSON(raw, id, u.String())
}

type hypemResp struct {
	ID       string  `json:"itemid"`
	Title    string  `json:"title"`
	Artist   string  `json:"artist"`
	Duration float64 `json:"time"`
	URL      string  `json:"url"`
}

// ParseSourceJSON разбирает JSON аудиоисточника Hype Machine.
func ParseSourceJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp hypemResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Hype Machine: %w", err)
	}
	id := resp.ID
	if id == "" {
		id = fallbackID
	}
	if resp.URL == "" {
		return nil, fmt.Errorf("аудиопоток Hype Machine %s не найден", id)
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      resp.Title,
		Track:      resp.Title,
		Artist:     resp.Artist,
		Uploader:   resp.Artist,
		Duration:   resp.Duration,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "hypem",
		Formats: []model.Format{{
			ID:       "mp3",
			URL:      resp.URL,
			Ext:      "mp3",
			ACodec:   "mp3",
			VCodec:   "none",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  1000,
		}},
	}, nil
}

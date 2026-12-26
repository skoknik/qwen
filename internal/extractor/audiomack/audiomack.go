// Package audiomack — экстрактор Audiomack (1-to-1 аналог yt_dlp/extractor/audiomack.py).
package audiomack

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

func (e *Extractor) Name() string { return "audiomack" }

func (e *Extractor) Domains() []string {
	return []string{"audiomack.com"}
}

var reSongPath = regexp.MustCompile(`^/([^/]+)/song/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSongPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reSongPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("некорректный URL Audiomack: %s", u)
	}
	artist, slug := m[1], m[2]
	apiURL := fmt.Sprintf("https://api.audiomack.com/v1/music/song/%s/%s", artist, slug)
	raw, err := opts.Client.GetContext(ctx, apiURL, map[string]string{
		"Referer": "https://audiomack.com/",
	})
	if err != nil {
		return nil, fmt.Errorf("Audiomack API: %w", err)
	}
	return ParseSongAPI(raw, slug, u.String())
}

type amResp struct {
	Results struct {
		ID           string  `json:"id"`
		Title        string  `json:"title"`
		Artist       string  `json:"artist"`
		Duration     float64 `json:"duration"`
		Image        string  `json:"image"`
		StreamingURL string  `json:"streaming_url"`
	} `json:"results"`
}

// ParseSongAPI разбирает JSON ответа api.audiomack.com/v1/music/song/...
func ParseSongAPI(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var ar amResp
	if err := json.Unmarshal(data, &ar); err != nil {
		return nil, fmt.Errorf("разбор JSON Audiomack: %w", err)
	}
	if ar.Results.StreamingURL == "" {
		return nil, fmt.Errorf("аудиопоток Audiomack не найден")
	}
	id := ar.Results.ID
	if id == "" {
		id = fallbackID
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      ar.Results.Title,
		Uploader:   ar.Results.Artist,
		Duration:   ar.Results.Duration,
		Thumbnail:  ar.Results.Image,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "audiomack",
		Formats: []model.Format{{
			ID:       "audio",
			URL:      ar.Results.StreamingURL,
			Ext:      "m4a",
			VCodec:   "none",
			ACodec:   "aac",
			Protocol: "https",
			HasAudio: true,
			Quality:  192,
			Label:    "audiomack stream",
		}},
	}, nil
}

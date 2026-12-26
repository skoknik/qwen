// Package podchaser — экстрактор Podchaser podchaser.com (1-to-1 аналог yt_dlp/extractor/podchaser.py).
package podchaser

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

func (e *Extractor) Name() string { return "podchaser" }

func (e *Extractor) Domains() []string {
	return []string{"podchaser.com", "www.podchaser.com"}
}

var rePodchaserID = regexp.MustCompile(`/episodes/[^/?#]+-(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePodchaserID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "podchaser"
	if m := rePodchaserID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := "https://api.podchaser.com/episodes/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Podchaser API: %w", err)
	}
	return ParseEpisodeJSON(raw, id, u.String())
}

type podchaserEp struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Length      float64 `json:"length"`
	ImageURL    string  `json:"imageUrl"`
	AudioURL    string  `json:"audioUrl"`
}

// ParseEpisodeJSON разбирает JSON эпизода Podchaser.
func ParseEpisodeJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var ep podchaserEp
	if err := json.Unmarshal(data, &ep); err != nil {
		return nil, fmt.Errorf("разбор JSON Podchaser: %w", err)
	}
	if ep.AudioURL == "" {
		return nil, fmt.Errorf("аудиопоток Podchaser %s не найден", id)
	}
	if ep.ID != "" {
		id = ep.ID
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       ep.Title,
		Description: ep.Description,
		Duration:    ep.Length,
		Thumbnail:   ep.ImageURL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "podchaser",
		Formats: []model.Format{{
			ID:       "podchaser-mp3",
			URL:      ep.AudioURL,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  128,
		}},
	}, nil
}

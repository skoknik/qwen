// Package playerfm — экстрактор Player FM player.fm (1-to-1 аналог yt_dlp/extractor/playerfm.py).
package playerfm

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

func (e *Extractor) Name() string { return "playerfm" }

func (e *Extractor) Domains() []string {
	return []string{"player.fm", "www.player.fm"}
}

var rePlayerFMPath = regexp.MustCompile(`/series/([^/]+)/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePlayerFMPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "playerfm"
	if m := rePlayerFMPath.FindStringSubmatch(u.Path); m != nil {
		id = m[2]
	}
	apiURL := u.String() + ".json"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("PlayerFM API: %w", err)
	}
	return ParseEpisodeJSON(raw, id, u.String())
}

type playerFMEpisode struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	ImageURL    string  `json:"imageUrl"`
	URL         string  `json:"url"`
}

// ParseEpisodeJSON разбирает JSON эпизода Player FM.
func ParseEpisodeJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var ep playerFMEpisode
	if err := json.Unmarshal(data, &ep); err != nil {
		return nil, fmt.Errorf("разбор JSON PlayerFM: %w", err)
	}
	if ep.URL == "" {
		return nil, fmt.Errorf("аудиопоток PlayerFM %s не найден", id)
	}
	if ep.ID != "" {
		id = ep.ID
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       ep.Title,
		Description: ep.Description,
		Duration:    ep.Duration,
		Thumbnail:   ep.ImageURL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "playerfm",
		Formats: []model.Format{{
			ID:       "playerfm-mp3",
			URL:      ep.URL,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  128,
		}},
	}, nil
}

// Package reverbnation — экстрактор ReverbNation (1-to-1 аналог yt_dlp/extractor/reverbnation.py).
package reverbnation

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

func (e *Extractor) Name() string { return "reverbnation" }

func (e *Extractor) Domains() []string {
	return []string{"reverbnation.com", "www.reverbnation.com"}
}

var reReverbID = regexp.MustCompile(`/song/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reReverbID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reReverbID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID ReverbNation из %s", u)
	}
	id := m[1]
	apiURL := "https://api.reverbnation.com/song/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("ReverbNation API: %w", err)
	}
	return ParseSongJSON(raw, id, u.String())
}

type reverbSong struct {
	ID       json.Number `json:"id"`
	Name     string      `json:"name"`
	Duration float64     `json:"duration"`
	URL      string      `json:"url"`
	Image    string      `json:"image"`
	Artist   struct {
		Name string `json:"name"`
	} `json:"artist"`
}

// ParseSongJSON разбирает JSON композиции ReverbNation.
func ParseSongJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var s reverbSong
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("разбор JSON ReverbNation: %w", err)
	}
	id := s.ID.String()
	if id == "" {
		id = fallbackID
	}
	if s.URL == "" {
		return nil, fmt.Errorf("аудиопоток ReverbNation %s не найден", id)
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      s.Name,
		Track:      s.Name,
		Artist:     s.Artist.Name,
		Uploader:   s.Artist.Name,
		Duration:   s.Duration,
		Thumbnail:  s.Image,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "reverbnation",
		Formats: []model.Format{{
			ID:       "mp3",
			URL:      s.URL,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  192,
		}},
	}, nil
}

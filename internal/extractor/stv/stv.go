// Package stv — экстрактор STV Player player.stv.tv (1-to-1 аналог yt_dlp/extractor/stv.py).
package stv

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

func (e *Extractor) Name() string { return "stv" }

func (e *Extractor) Domains() []string {
	return []string{"stv.tv", "player.stv.tv"}
}

var reSTVPath = regexp.MustCompile(`/episode/([a-z0-9]+)/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSTVPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reSTVPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID STV из %s", u)
	}
	epID := m[1]
	apiURL := "https://player.api.stv.tv/v1/episodes/" + epID
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("STV API: %w", err)
	}
	return ParseEpisodeJSON(raw, epID, u.String())
}

type stvResp struct {
	Results struct {
		ID          string  `json:"guid"`
		Title       string  `json:"title"`
		Summary     string  `json:"summary"`
		Duration    float64 `json:"duration"`
		Series      string  `json:"programmeName"`
		Thumbnail   string  `json:"imageUrl"`
		Brightcove  string  `json:"videoId"`
		StreamURL   string  `json:"streamUrl"`
	} `json:"results"`
}

// ParseEpisodeJSON разбирает JSON эпизода STV Player.
func ParseEpisodeJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp stvResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON STV: %w", err)
	}
	r := resp.Results
	id := r.ID
	if id == "" {
		id = fallbackID
	}
	if r.StreamURL == "" {
		return nil, fmt.Errorf("поток STV %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       r.Title,
		Description: r.Summary,
		Duration:    r.Duration,
		Series:      r.Series,
		Thumbnail:   r.Thumbnail,
		Uploader:    "STV Player",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "stv",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      r.StreamURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

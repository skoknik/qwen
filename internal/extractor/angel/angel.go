// Package angel — экстрактор Angel Studios angel.com (1-to-1 аналог yt_dlp/extractor/angel.py).
package angel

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

func (e *Extractor) Name() string { return "angel" }

func (e *Extractor) Domains() []string {
	return []string{"angel.com", "www.angel.com"}
}

var reAngelPath = regexp.MustCompile(`/watch/([^/]+)/episode/([a-f0-9-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAngelPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "angel"
	if m := reAngelPath.FindStringSubmatch(u.Path); m != nil {
		id = m[2]
	}
	apiURL := "https://api.angel.com/v1/episodes/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Angel Studios API: %w", err)
	}
	return ParseEpisodeJSON(raw, id, u.String())
}

type angelEpisode struct {
	GUID        string  `json:"guid"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"posterUrl"`
	StreamURL   string  `json:"streamUrl"`
}

// ParseEpisodeJSON разбирает JSON эпизода Angel Studios.
func ParseEpisodeJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var ep angelEpisode
	if err := json.Unmarshal(data, &ep); err != nil {
		return nil, fmt.Errorf("разбор JSON Angel Studios: %w", err)
	}
	if ep.StreamURL == "" {
		return nil, fmt.Errorf("поток Angel Studios %s не найден", id)
	}
	if ep.GUID != "" {
		id = ep.GUID
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       ep.Title,
		Description: ep.Description,
		Duration:    ep.Duration,
		Thumbnail:   ep.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "angel",
		Formats: []model.Format{{
			ID:       "angel-hls",
			URL:      ep.StreamURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

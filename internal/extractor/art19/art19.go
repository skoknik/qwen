// Package art19 — экстрактор подкастов ART19 art19.com (1-to-1 аналог yt_dlp/extractor/art19.py).
package art19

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

func (e *Extractor) Name() string { return "art19" }

func (e *Extractor) Domains() []string {
	return []string{"art19.com", "www.art19.com", "rss.art19.com"}
}

var reArt19ID = regexp.MustCompile(`/episodes/([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reArt19ID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reArt19ID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID ART19 из %s", u)
	}
	id := m[1]
	apiURL := "https://art19.com/episodes/" + id + "/embed"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("ART19 API: %w", err)
	}
	return ParseEpisodeJSON(raw, id, u.String())
}

type art19Resp struct {
	Content struct {
		EpisodeTitle string  `json:"episode_title"`
		SeriesTitle  string  `json:"series_title"`
		Summary      string  `json:"episode_summary"`
		Duration     float64 `json:"duration"`
		Media        struct {
			MP3 struct {
				URL string `json:"url"`
			} `json:"mp3"`
		} `json:"media"`
	} `json:"content"`
}

// ParseEpisodeJSON разбирает JSON эпизода подкаста ART19.
func ParseEpisodeJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var resp art19Resp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON ART19: %w", err)
	}
	c := resp.Content
	if c.Media.MP3.URL == "" {
		return nil, fmt.Errorf("аудиопоток ART19 %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       c.EpisodeTitle,
		Series:      c.SeriesTitle,
		Uploader:    c.SeriesTitle,
		Description: c.Summary,
		Duration:    c.Duration,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "art19",
		Formats: []model.Format{{
			ID:       "mp3",
			URL:      c.Media.MP3.URL,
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

// Package podbayfm — экстрактор Podbay podbay.fm (1-to-1 аналог yt_dlp/extractor/podbayfm.py).
package podbayfm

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

func (e *Extractor) Name() string { return "podbayfm" }

func (e *Extractor) Domains() []string {
	return []string{"podbay.fm", "www.podbay.fm"}
}

var rePodbayPath = regexp.MustCompile(`/p/([^/]+)/e/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePodbayPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := rePodbayPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь эпизод Podbay из %s", u)
	}
	id := m[2]
	apiURL := "https://podbay.fm/api/episode?slug=" + url.QueryEscape(m[1]) + "&timestamp=" + url.QueryEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Podbay API: %w", err)
	}
	return ParseEpisodeJSON(raw, id, u.String())
}

type podbayResp struct {
	Episode struct {
		ID          string  `json:"id"`
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"duration"`
		Image       string  `json:"image"`
		MediaURL    string  `json:"mediaURL"`
	} `json:"episode"`
}

// ParseEpisodeJSON разбирает JSON эпизода Podbay.fm.
func ParseEpisodeJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var r podbayResp
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON Podbay: %w", err)
	}
	ep := r.Episode
	if ep.MediaURL == "" {
		return nil, fmt.Errorf("аудиопоток Podbay %s не найден", id)
	}
	if ep.ID != "" {
		id = ep.ID
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       ep.Title,
		Description: ep.Description,
		Duration:    ep.Duration,
		Thumbnail:   ep.Image,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "podbayfm",
		Formats: []model.Format{{
			ID:       "podbay-mp3",
			URL:      ep.MediaURL,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  128,
		}},
	}, nil
}

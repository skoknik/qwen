// Package tv2dk — экстрактор TV 2 Denmark tv2.dk / play.tv2.dk (1-to-1 аналог yt_dlp/extractor/tv2dk.py).
package tv2dk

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

func (e *Extractor) Name() string { return "tv2dk" }

func (e *Extractor) Domains() []string {
	return []string{"tv2.dk", "www.tv2.dk", "play.tv2.dk", "nyheder.tv2.dk", "sport.tv2.dk"}
}

var reTV2DKID = regexp.MustCompile(`(?:video|program|afsnit)[/-]([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTV2DKID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reTV2DKID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID TV 2 DK из %s", u)
	}
	id := m[1]
	apiURL := "https://api.tv2.dk/v1/videos/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("TV 2 DK API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type tv2dkResp struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	HLS         string  `json:"hlsUrl"`
}

// ParseVideoJSON разбирает JSON видео TV 2 Denmark.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp tv2dkResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON TV 2 DK: %w", err)
	}
	id := resp.ID
	if id == "" {
		id = fallbackID
	}
	if resp.HLS == "" {
		return nil, fmt.Errorf("поток TV 2 DK %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.Description,
		Duration:    resp.Duration,
		Uploader:    "TV 2 Denmark",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "tv2dk",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      resp.HLS,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

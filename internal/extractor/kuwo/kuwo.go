// Package kuwo — экстрактор Kuwo Music kuwo.cn (1-to-1 аналог yt_dlp/extractor/kuwo.py).
package kuwo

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

func (e *Extractor) Name() string { return "kuwo" }

func (e *Extractor) Domains() []string {
	return []string{"kuwo.cn", "www.kuwo.cn", "yinyue.kuwo.cn"}
}

var reKuwoID = regexp.MustCompile(`/(?:play_detail|yinyue)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reKuwoID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reKuwoID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Kuwo из %s", u)
	}
	id := m[1]
	apiURL := "https://www.kuwo.cn/api/www/music/musicInfo?mid=" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Kuwo API: %w", err)
	}
	return ParseTrackJSON(raw, id, u.String())
}

type kuwoResp struct {
	Data struct {
		RID      json.Number `json:"rid"`
		Name     string      `json:"name"`
		Artist   string      `json:"artist"`
		Album    string      `json:"album"`
		Duration float64     `json:"duration"`
		Pic      string      `json:"pic"`
		URL      string      `json:"url"`
	} `json:"data"`
}

// ParseTrackJSON разбирает JSON трека Kuwo Music.
func ParseTrackJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp kuwoResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Kuwo: %w", err)
	}
	d := resp.Data
	id := d.RID.String()
	if id == "" {
		id = fallbackID
	}
	if d.URL == "" {
		return nil, fmt.Errorf("аудиопоток Kuwo %s не найден", id)
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      d.Name,
		Track:      d.Name,
		Artist:     d.Artist,
		Album:      d.Album,
		Uploader:   d.Artist,
		Duration:   d.Duration,
		Thumbnail:  d.Pic,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "kuwo",
		Formats: []model.Format{{
			ID:       "mp3",
			URL:      d.URL,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  320,
		}},
	}, nil
}

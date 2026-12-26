// Package toutiao — экстрактор Toutiao toutiao.com (1-to-1 аналог yt_dlp/extractor/toutiao.py).
package toutiao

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

func (e *Extractor) Name() string { return "toutiao" }

func (e *Extractor) Domains() []string {
	return []string{"toutiao.com", "www.toutiao.com", "m.toutiao.com"}
}

var reTTID = regexp.MustCompile(`/(?:video|a|i)/?(\d{15,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTTID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reTTID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Toutiao из %s", u)
	}
	id := m[1]
	apiURL := "https://www.toutiao.com/api/pc/info?group_id=" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Toutiao API: %w", err)
	}
	return ParseInfoJSON(raw, id, u.String())
}

type ttResp struct {
	Data struct {
		Title    string  `json:"title"`
		Duration float64 `json:"duration"`
		Poster   string  `json:"poster_url"`
		VideoURL string  `json:"video_url"`
		Author   string  `json:"source"`
	} `json:"data"`
}

// ParseInfoJSON разбирает JSON видео Toutiao.
func ParseInfoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var resp ttResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Toutiao: %w", err)
	}
	d := resp.Data
	if d.VideoURL == "" {
		return nil, fmt.Errorf("поток Toutiao %s не найден", id)
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      d.Title,
		Duration:   d.Duration,
		Thumbnail:  d.Poster,
		Uploader:   d.Author,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "toutiao",
		Formats: []model.Format{{
			ID:       "mp4",
			URL:      d.VideoURL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}

// Package beatport — экстрактор Beatport beatport.com (1-to-1 аналог yt_dlp/extractor/beatport.py).
package beatport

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

func (e *Extractor) Name() string { return "beatport" }

func (e *Extractor) Domains() []string {
	return []string{"beatport.com", "www.beatport.com"}
}

var reBPID = regexp.MustCompile(`/track/[^/?#]+/(\d+)`)
var reBPNext = regexp.MustCompile(`<script[^>]+id=["']__NEXT_DATA__["'][^>]*>([\s\S]*?)</script>`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBPID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reBPID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Beatport из %s", u)
	}
	id := m[1]
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка Beatport: %w", err)
	}
	nm := reBPNext.FindSubmatch(page)
	if nm == nil {
		return nil, fmt.Errorf("данные трека Beatport %s не найдены", id)
	}
	return ParseTrackJSON(nm[1], id, u.String())
}

type bpResp struct {
	Track struct {
		ID         int64   `json:"id"`
		Name       string  `json:"name"`
		Artist     string  `json:"artist"`
		DurationMs float64 `json:"length_ms"`
		SampleURL  string  `json:"sample_url"`
	} `json:"track"`
}

// ParseTrackJSON разбирает JSON превью-трека Beatport.
func ParseTrackJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp bpResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Beatport: %w", err)
	}
	tr := resp.Track
	id := fallbackID
	if tr.ID > 0 {
		id = fmt.Sprintf("%d", tr.ID)
	}
	if tr.SampleURL == "" {
		return nil, fmt.Errorf("аудиопоток Beatport %s не найден", id)
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      tr.Name,
		Track:      tr.Name,
		Artist:     tr.Artist,
		Uploader:   tr.Artist,
		Duration:   tr.DurationMs / 1000,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "beatport",
		Formats: []model.Format{{
			ID:       "mp3",
			URL:      tr.SampleURL,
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

// Package ximalaya — экстрактор Ximalaya ximalaya.com (1-to-1 аналог yt_dlp/extractor/ximalaya.py).
package ximalaya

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

func (e *Extractor) Name() string { return "ximalaya" }

func (e *Extractor) Domains() []string {
	return []string{"ximalaya.com", "www.ximalaya.com", "m.ximalaya.com"}
}

var reXimalayaID = regexp.MustCompile(`/sound/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reXimalayaID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reXimalayaID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Ximalaya из %s", u)
	}
	id := m[1]
	apiURL := "https://www.ximalaya.com/revision/play/v1/audio?id=" + id + "&ptype=1"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Ximalaya API: %w", err)
	}
	return ParseAudioJSON(raw, id, u.String())
}

type ximalayaResp struct {
	Data struct {
		TrackID  json.Number `json:"trackId"`
		Title    string      `json:"trackName"`
		Album    string      `json:"albumName"`
		Duration float64     `json:"duration"`
		Src      string      `json:"src"`
	} `json:"data"`
}

// ParseAudioJSON разбирает JSON аудиодорожки Ximalaya.
func ParseAudioJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp ximalayaResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Ximalaya: %w", err)
	}
	d := resp.Data
	id := d.TrackID.String()
	if id == "" {
		id = fallbackID
	}
	if d.Src == "" {
		return nil, fmt.Errorf("аудиопоток Ximalaya %s не найден", id)
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      d.Title,
		Album:      d.Album,
		Duration:   d.Duration,
		Uploader:   "Ximalaya",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "ximalaya",
		Formats: []model.Format{{
			ID:       "m4a",
			URL:      d.Src,
			Ext:      "m4a",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  128,
		}},
	}, nil
}

// Package lsm — экстрактор LSM / REplay.lv (Латвийское общественное медиа) lsm.lv (1-to-1 аналог yt_dlp/extractor/lsm.py).
package lsm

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

func (e *Extractor) Name() string { return "lsm" }

func (e *Extractor) Domains() []string {
	return []string{"lsm.lv", "www.lsm.lv", "replay.lsm.lv", "eng.lsm.lv", "rus.lsm.lv"}
}

var reLSMID = regexp.MustCompile(`/(?:ieraksts|raksts|video)/[^/]+/(?:a)?(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reLSMID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reLSMID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID LSM из %s", u)
	}
	id := m[1]
	apiURL := "https://replay.lsm.lv/api/v1/episodes/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("LSM API: %w", err)
	}
	return ParseEpisodeJSON(raw, id, u.String())
}

type lsmEpisodeResp struct {
	ID          json.Number `json:"id"`
	Title       string      `json:"title"`
	Description string      `json:"description"`
	Duration    float64     `json:"duration"`
	Poster      string      `json:"poster"`
	Source      struct {
		HLS  string `json:"hls"`
		DASH string `json:"dash"`
		MP4  string `json:"mp4"`
	} `json:"source"`
}

// ParseEpisodeJSON разбирает JSON эпизода replay.lsm.lv.
func ParseEpisodeJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var ep lsmEpisodeResp
	if err := json.Unmarshal(data, &ep); err != nil {
		return nil, fmt.Errorf("разбор JSON LSM: %w", err)
	}
	id := ep.ID.String()
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       ep.Title,
		Description: ep.Description,
		Duration:    ep.Duration,
		Thumbnail:   ep.Poster,
		Uploader:    "LSM",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "lsm",
	}
	if ep.Source.HLS != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      ep.Source.HLS,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if ep.Source.DASH != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "dash",
			URL:      ep.Source.DASH,
			Ext:      "mp4",
			Protocol: "dash",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if ep.Source.MP4 != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "mp4",
			URL:      ep.Source.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки LSM %s не найдены", id)
	}
	return info, nil
}

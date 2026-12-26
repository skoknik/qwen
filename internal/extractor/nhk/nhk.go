// Package nhk — экстрактор NHK World / NHK nhk.or.jp (1-to-1 аналог yt_dlp/extractor/nhk.py).
package nhk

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

func (e *Extractor) Name() string { return "nhk" }

func (e *Extractor) Domains() []string {
	return []string{"nhk.or.jp", "www3.nhk.or.jp"}
}

var reNHKVod = regexp.MustCompile(`/nhkworld/en/(?:ondemand/video|shows)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNHKVod.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reNHKVod.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID NHK из %s", u)
	}
	id := m[1]
	apiURL := "https://nwapi.nhk.jp/nhkworld/vodpglist/v7b/en/voice/list.json?id=" + url.QueryEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("NHK World API: %w", err)
	}
	return ParseVodJSON(raw, id, u.String())
}

type nhkVod struct {
	Data struct {
		Episodes []struct {
			VODID       string `json:"vod_id"`
			Title       string `json:"title_clean"`
			Description string `json:"description_clean"`
			Duration    int    `json:"movie_duration"`
			Image       string `json:"image"`
			HLS         string `json:"hls"`
		} `json:"episodes"`
	} `json:"data"`
}

// ParseVodJSON разбирает JSON-ответ NHK World VOD.
func ParseVodJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var v nhkVod
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON NHK: %w", err)
	}
	if len(v.Data.Episodes) == 0 {
		return nil, fmt.Errorf("эпизод NHK %s не найден", fallbackID)
	}
	ep := v.Data.Episodes[0]
	id := ep.VODID
	if id == "" {
		id = fallbackID
	}
	if ep.HLS == "" {
		return nil, fmt.Errorf("HLS-поток NHK %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       ep.Title,
		Description: ep.Description,
		Duration:    float64(ep.Duration),
		Thumbnail:   ep.Image,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "nhk",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      ep.HLS,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

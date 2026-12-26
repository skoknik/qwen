// Package mxplayer — экстрактор MX Player mxplayer.in (1-to-1 аналог yt_dlp/extractor/mxplayer.py).
package mxplayer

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

func (e *Extractor) Name() string { return "mxplayer" }

func (e *Extractor) Domains() []string {
	return []string{"mxplayer.in", "www.mxplayer.in"}
}

var reMXPlayerID = regexp.MustCompile(`/(?:movie|show/[^/]+/[^/]+)/[^/]+-([a-f0-9]{32})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMXPlayerID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reMXPlayerID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID MX Player из %s", u)
	}
	id := m[1]
	apiURL := "https://api.mxplayer.in/v1/web/detail/video?type=episode&id=" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("MX Player API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type mxVideo struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Stream      struct {
		HLS struct {
			High string `json:"high"`
			Base string `json:"base"`
		} `json:"hls"`
		DASH struct {
			High string `json:"high"`
		} `json:"dash"`
	} `json:"stream"`
}

// ParseVideoJSON разбирает JSON api.mxplayer.in/v1/web/detail/video.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var v mxVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON MX Player: %w", err)
	}
	id := v.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    v.Duration,
		Uploader:    "MX Player",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "mxplayer",
	}
	hls := v.Stream.HLS.High
	if hls == "" {
		hls = v.Stream.HLS.Base
	}
	if hls != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      hls,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if v.Stream.DASH.High != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "dash",
			URL:      v.Stream.DASH.High,
			Ext:      "mp4",
			Protocol: "dash",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки MX Player %s не найдены", id)
	}
	return info, nil
}

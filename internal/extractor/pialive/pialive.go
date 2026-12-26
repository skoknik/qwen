// Package pialive — экстрактор PIA LIVE STREAM pia-live-stream.jp (1-to-1 аналог yt_dlp/extractor/pialive.py).
package pialive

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

func (e *Extractor) Name() string { return "pialive" }

func (e *Extractor) Domains() []string {
	return []string{"pia-live-stream.jp", "t.pia.jp"}
}

var rePiaLiveID = regexp.MustCompile(`/perf/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePiaLiveID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "pialive"
	if m := rePiaLiveID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://pia-live-stream.jp/api/perf/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("PIA Live: %w", err)
	}
	return ParsePerfJSON(raw, id, u.String())
}

type piaPerf struct {
	Title     string  `json:"title"`
	Duration  float64 `json:"duration"`
	IsLive    bool    `json:"is_live"`
	StreamURL string  `json:"stream_url"`
	Poster    string  `json:"poster"`
}

// ParsePerfJSON разбирает JSON-метаданные концерта PIA LIVE STREAM.
func ParsePerfJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var p piaPerf
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		return nil, fmt.Errorf("разбор JSON PIA Live: %w", err)
	}
	if p.StreamURL == "" {
		return nil, fmt.Errorf("поток PIA Live %s не найден", id)
	}
	title := p.Title
	if title == "" {
		title = "PIA Live " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Duration:   p.Duration,
		Thumbnail:  p.Poster,
		IsLive:     p.IsLive,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "pialive",
		Formats: []model.Format{{
			ID:       "pialive-hls",
			URL:      p.StreamURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

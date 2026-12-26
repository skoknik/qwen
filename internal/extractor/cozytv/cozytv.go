// Package cozytv — экстрактор Cozy.tv cozy.tv (1-to-1 аналог yt_dlp/extractor/cozytv.py).
package cozytv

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

func (e *Extractor) Name() string { return "cozytv" }

func (e *Extractor) Domains() []string {
	return []string{"cozy.tv", "www.cozy.tv"}
}

var reCozyPath = regexp.MustCompile(`^/([A-Za-z0-9_-]+)/replays/([A-Za-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCozyPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	channel, id := "cozy", "replay"
	if m := reCozyPath.FindStringSubmatch(u.Path); m != nil {
		channel, id = m[1], m[2]
	}
	apiURL := fmt.Sprintf("https://api.cozy.tv/cache/%s/replay/%s", url.PathEscape(channel), url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("CozyTV: %w", err)
	}
	return ParseReplayJSON(raw, channel, id, u.String())
}

type cozyReplay struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLS         string  `json:"hls"`
}

// ParseReplayJSON разбирает JSON-метаданные записи стрима Cozy.tv.
func ParseReplayJSON(raw, channel, id, pageURL string) (*model.VideoInfo, error) {
	var r cozyReplay
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		return nil, fmt.Errorf("разбор JSON CozyTV: %w", err)
	}
	if r.HLS == "" {
		return nil, fmt.Errorf("потоки CozyTV %s не найдены", id)
	}
	title := r.Title
	if title == "" {
		title = "CozyTV " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: r.Description,
		Uploader:    channel,
		Duration:    r.Duration,
		Thumbnail:   r.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "cozytv",
		Formats: []model.Format{{
			ID:       "cozy-hls",
			URL:      r.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

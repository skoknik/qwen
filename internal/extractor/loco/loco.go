// Package loco — экстрактор Loco loco.gg (1-to-1 аналог yt_dlp/extractor/loco.py).
package loco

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

func (e *Extractor) Name() string { return "loco" }

func (e *Extractor) Domains() []string {
	return []string{"loco.gg", "www.loco.gg", "loco.com"}
}

var reLocoID = regexp.MustCompile(`/streamers/([^/?#]+)|/stream/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reLocoID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "loco"
	if m := reLocoID.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	apiURL := fmt.Sprintf("https://api.getloconow.com/v1/streams/%s/", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Loco: %w", err)
	}
	return ParseStreamJSON(raw, id, u.String())
}

type locoStream struct {
	Title      string  `json:"title"`
	Streamer   string  `json:"streamer_name"`
	Duration   float64 `json:"duration"`
	Thumbnail  string  `json:"thumbnail_url"`
	IsLive     bool    `json:"is_live"`
	StreamURL  string  `json:"stream_url"`
	PlaybackID string  `json:"playback_url"`
}

// ParseStreamJSON разбирает JSON-метаданные стрима Loco.
func ParseStreamJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var s locoStream
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return nil, fmt.Errorf("разбор JSON Loco: %w", err)
	}
	streamURL := s.StreamURL
	if streamURL == "" {
		streamURL = s.PlaybackID
	}
	if streamURL == "" {
		return nil, fmt.Errorf("поток Loco %s не найден", id)
	}
	title := s.Title
	if title == "" {
		title = "Loco " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   s.Streamer,
		Duration:   s.Duration,
		Thumbnail:  s.Thumbnail,
		IsLive:     s.IsLive,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "loco",
		Formats: []model.Format{{
			ID:       "loco-hls",
			URL:      streamURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

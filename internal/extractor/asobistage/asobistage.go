// Package asobistage — экстрактор ASOBISTAGE (онлайн-концерты, Япония) asobistage.asobistore.jp (1-to-1 аналог yt_dlp/extractor/asobistage.py).
package asobistage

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

func (e *Extractor) Name() string { return "asobistage" }

func (e *Extractor) Domains() []string {
	return []string{"asobistage.asobistore.jp"}
}

var reAsobiStagePath = regexp.MustCompile(`/event/([^/]+)/player/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAsobiStagePath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "asobistage"
	if m := reAsobiStagePath.FindStringSubmatch(u.Path); m != nil {
		id = m[1] + "_" + m[2]
	}
	apiURL := fmt.Sprintf("https://asobistage.asobistore.jp/api/v1/stream/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("AsobiStage: %w", err)
	}
	return ParseStreamJSON(raw, id, u.String())
}

type asobiStageStream struct {
	EventTitle string `json:"event_title"`
	Poster     string `json:"poster"`
	IsLive     bool   `json:"is_live"`
	StreamURL  string `json:"stream_url"`
}

// ParseStreamJSON разбирает JSON-метаданные трансляции ASOBISTAGE.
func ParseStreamJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var s asobiStageStream
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return nil, fmt.Errorf("разбор JSON AsobiStage: %w", err)
	}
	if s.StreamURL == "" {
		return nil, fmt.Errorf("поток AsobiStage %s не найден", id)
	}
	title := s.EventTitle
	if title == "" {
		title = "ASOBISTAGE " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Thumbnail:  s.Poster,
		IsLive:     s.IsLive,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "asobistage",
		Formats: []model.Format{{
			ID:       "asobistage-hls",
			URL:      s.StreamURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

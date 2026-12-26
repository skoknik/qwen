// Package eplus — экстрактор e+ Streaming+ (Япония) live.eplus.jp (1-to-1 аналог yt_dlp/extractor/eplus.py).
package eplus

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

func (e *Extractor) Name() string { return "eplus" }

func (e *Extractor) Domains() []string {
	return []string{"live.eplus.jp", "eplus.jp"}
}

var (
	reEplusID   = regexp.MustCompile(`/ex/player\?ib=([^&]+)`)
	reEplusData = regexp.MustCompile(`(?s)var\s+app\s*=\s*(\{.*?\});`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return u.Path == "/ex/player" && u.Query().Get("ib") != ""
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	ib := u.Query().Get("ib")
	if ib == "" {
		return nil, fmt.Errorf("не удалось извлечь ib e+ из %s", u)
	}
	raw, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("e+ Streaming+ HTML: %w", err)
	}
	m := reEplusData.FindSubmatch(raw)
	if m == nil {
		return nil, fmt.Errorf("данные трансляции e+ %s не найдены", ib)
	}
	return ParseAppJSON(m[1], ib, u.String())
}

type eplusApp struct {
	ID         string   `json:"id"`
	EventName  string   `json:"event_name"`
	Poster     string   `json:"poster"`
	Channels   []string `json:"channels"`
}

// ParseAppJSON разбирает JSON параметров трансляции e+ Streaming+.
func ParseAppJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var app eplusApp
	if err := json.Unmarshal(data, &app); err != nil {
		return nil, fmt.Errorf("разбор JSON e+: %w", err)
	}
	id := app.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      app.EventName,
		Thumbnail:  app.Poster,
		Uploader:   "e+ Streaming+",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "eplus",
	}
	for i, ch := range app.Channels {
		if ch == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fmt.Sprintf("hls-%d", i), URL: ch, ManifestURL: ch,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("каналы e+ %s не найдены", id)
	}
	return info, nil
}

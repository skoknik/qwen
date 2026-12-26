// Package zaiko — экстрактор Zaiko (Япония) zaiko.io (1-to-1 аналог yt_dlp/extractor/zaiko.py).
package zaiko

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

func (e *Extractor) Name() string { return "zaiko" }

func (e *Extractor) Domains() []string {
	return []string{"zaiko.io", "www.zaiko.io"}
}

var (
	reZaikoEvent  = regexp.MustCompile(`/event/(\d+)/stream/(\d+)`)
	reZaikoStream = regexp.MustCompile(`(?s)stream-meta\s*=\s*'(\{.*?\})'`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reZaikoEvent.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reZaikoEvent.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Zaiko из %s", u)
	}
	raw, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("Zaiko HTML: %w", err)
	}
	sm := reZaikoStream.FindSubmatch(raw)
	if sm == nil {
		return nil, fmt.Errorf("метаданные стрима Zaiko %s не найдены", m[2])
	}
	return ParseStreamMetaJSON(sm[1], m[2], u.String())
}

type zaikoMeta struct {
	EventID    string  `json:"event_id"`
	Title      string  `json:"title"`
	Poster     string  `json:"poster"`
	Duration   float64 `json:"duration"`
	Endpoint   string  `json:"endpoint"`
	HLSURL     string  `json:"hls_url"`
	ArtistName string  `json:"artist_name"`
}

// ParseStreamMetaJSON разбирает JSON метаданных стрима Zaiko.
func ParseStreamMetaJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var m zaikoMeta
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("разбор JSON Zaiko: %w", err)
	}
	id := m.EventID
	if id == "" {
		id = fallbackID
	}
	uploader := m.ArtistName
	if uploader == "" {
		uploader = "Zaiko"
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      m.Title,
		Duration:   m.Duration,
		Thumbnail:  m.Poster,
		Uploader:   uploader,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "zaiko",
	}
	hls := m.HLSURL
	if hls == "" {
		hls = m.Endpoint
	}
	if hls != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: hls, ManifestURL: hls,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Zaiko %s не найдены", id)
	}
	return info, nil
}

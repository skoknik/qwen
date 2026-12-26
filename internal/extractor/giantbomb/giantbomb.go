// Package giantbomb — экстрактор Giant Bomb giantbomb.com (1-to-1 аналог yt_dlp/extractor/giantbomb.py).
package giantbomb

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

func (e *Extractor) Name() string { return "giantbomb" }

func (e *Extractor) Domains() []string {
	return []string{"giantbomb.com", "www.giantbomb.com"}
}

var reGBID = regexp.MustCompile(`/(?:videos|shows)/[^/?#]+/(\d+-\d+)`)
var reGBData = regexp.MustCompile(`data-video=["'](\{[^"']+\})["']`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reGBID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reGBID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Giant Bomb из %s", u)
	}
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка Giant Bomb: %w", err)
	}
	dm := reGBData.FindSubmatch(page)
	if dm == nil {
		return nil, fmt.Errorf("метаданные видео Giant Bomb %s не найдены", m[1])
	}
	return ParseVideoJSON(dm[1], m[1], u.String())
}

type gbVideo struct {
	GUID          string            `json:"guid"`
	Title         string            `json:"name"`
	LengthSeconds float64           `json:"lengthSeconds"`
	Poster        string            `json:"poster"`
	VideoStreams  map[string]string `json:"videoStreams"`
}

// ParseVideoJSON разбирает data-video JSON Giant Bomb.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var v gbVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Giant Bomb: %w", err)
	}
	id := v.GUID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      v.Title,
		Duration:   v.LengthSeconds,
		Thumbnail:  v.Poster,
		Uploader:   "Giant Bomb",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "giantbomb",
	}
	for label, streamURL := range v.VideoStreams {
		if streamURL == "" {
			continue
		}
		proto := "https"
		if label == "f4m_stream" || label == "progressive_hls" {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       label,
			Label:    label,
			URL:      streamURL,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Giant Bomb %s не найдены", id)
	}
	return info, nil
}

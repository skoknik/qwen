// Package tagesschau — экстрактор Tagesschau tagesschau.de (1-to-1 аналог yt_dlp/extractor/tagesschau.py).
package tagesschau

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

func (e *Extractor) Name() string { return "tagesschau" }

func (e *Extractor) Domains() []string {
	return []string{"tagesschau.de", "www.tagesschau.de"}
}

var reTSID = regexp.MustCompile(`/video/([^/?#]+-\d+)\.html|/multimedia/video/video-(\d+)\.html`)
var reTSConfig = regexp.MustCompile(`data-v=["'](\{[^"']+\})["']`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTSID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reTSID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Tagesschau из %s", u)
	}
	id := m[1]
	if id == "" {
		id = m[2]
	}
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка Tagesschau: %w", err)
	}
	cm := reTSConfig.FindSubmatch(page)
	if cm == nil {
		return nil, fmt.Errorf("конфигурация плеера Tagesschau %s не найдена", id)
	}
	return ParseMediaJSON(cm[1], id, u.String())
}

type tsResp struct {
	Title       string  `json:"headline"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Streams     struct {
		HLS    string `json:"h264xl"`
		Master string `json:"adaptivestreaming"`
		MP4    string `json:"h264m"`
	} `json:"streams"`
}

// ParseMediaJSON разбирает JSON видео Tagesschau.
func ParseMediaJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var resp tsResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Tagesschau: %w", err)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.Description,
		Duration:    resp.Duration,
		Uploader:    "tagesschau",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "tagesschau",
	}
	if resp.Streams.Master != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      resp.Streams.Master,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if resp.Streams.HLS != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "h264xl",
			URL:      resp.Streams.HLS,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if resp.Streams.MP4 != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "h264m",
			URL:      resp.Streams.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10480,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Tagesschau %s не найдены", id)
	}
	return info, nil
}

// Package bitmovin — экстрактор Bitmovin bitmovin.com (1-to-1 аналог yt_dlp/extractor/bitmovin.py).
package bitmovin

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

func (e *Extractor) Name() string { return "bitmovin" }

func (e *Extractor) Domains() []string {
	return []string{"streams.bitmovin.com", "bitmovin.com"}
}

var reBMID = regexp.MustCompile(`/([a-z0-9]{16,})/embed`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBMID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reBMID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Bitmovin из %s", u)
	}
	id := m[1]
	apiURL := "https://streams.bitmovin.com/" + id + "/config"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Bitmovin API: %w", err)
	}
	return ParseConfigJSON(raw, id, u.String())
}

type bmConfig struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Poster      string `json:"poster"`
	Sources     struct {
		HLS  string `json:"hls"`
		DASH string `json:"dash"`
	} `json:"sources"`
}

// ParseConfigJSON разбирает JSON конфигурации Bitmovin Streams.
func ParseConfigJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var cfg bmConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("разбор JSON Bitmovin: %w", err)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       cfg.Title,
		Description: cfg.Description,
		Thumbnail:   cfg.Poster,
		Uploader:    "Bitmovin",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "bitmovin",
	}
	if cfg.Sources.HLS != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      cfg.Sources.HLS,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if cfg.Sources.DASH != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "dash",
			URL:      cfg.Sources.DASH,
			Ext:      "mp4",
			Protocol: "dash",
			HasVideo: true,
			HasAudio: true,
			Quality:  10900,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Bitmovin %s не найдены", id)
	}
	return info, nil
}

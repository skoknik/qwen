// Package nova — экстрактор TV Nova (Чехия) nova.cz / tn.nova.cz (1-to-1 аналог yt_dlp/extractor/nova.py).
package nova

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

func (e *Extractor) Name() string { return "nova" }

func (e *Extractor) Domains() []string {
	return []string{"nova.cz", "tv.nova.cz", "tn.nova.cz", "novaplus.nova.cz", "voyo.nova.cz"}
}

var (
	reNovaPath   = regexp.MustCompile(`/(?:video|videa|clanek|zpravodajstvi)/[^/]+`)
	reNovaConfig = regexp.MustCompile(`(?s)playerConfig\s*=\s*(\{.*?\});`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNovaPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	raw, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("TV Nova HTML: %w", err)
	}
	m := reNovaConfig.FindSubmatch(raw)
	if m == nil {
		return nil, fmt.Errorf("конфигурация плеера TV Nova не найдена на %s", u)
	}
	return ParsePlayerConfigJSON(m[1], "nova", u.String())
}

type novaPlayerConfig struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	Tracks      struct {
		HLS []struct {
			Src string `json:"src"`
		} `json:"HLS"`
		MP4 []struct {
			Src string `json:"src"`
		} `json:"MP4"`
	} `json:"tracks"`
}

// ParsePlayerConfigJSON разбирает JSON-конфигурацию плеера TV Nova.
func ParsePlayerConfigJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var cfg novaPlayerConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("разбор JSON TV Nova: %w", err)
	}
	id := cfg.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       cfg.Title,
		Description: cfg.Description,
		Duration:    cfg.Duration,
		Thumbnail:   cfg.Poster,
		Uploader:    "TV Nova",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "nova",
	}
	for i, tr := range cfg.Tracks.HLS {
		if tr.Src == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fmt.Sprintf("hls-%d", i), URL: tr.Src, ManifestURL: tr.Src,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	for i, tr := range cfg.Tracks.MP4 {
		if tr.Src == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fmt.Sprintf("mp4-%d", i), URL: tr.Src,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки TV Nova %s не найдены", id)
	}
	return info, nil
}

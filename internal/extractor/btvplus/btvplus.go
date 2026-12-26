// Package btvplus — экстрактор bTV Plus (Болгария) btvplus.bg (1-to-1 аналог yt_dlp/extractor/btvplus.py).
package btvplus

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

func (e *Extractor) Name() string { return "btvplus" }

func (e *Extractor) Domains() []string {
	return []string{"btvplus.bg", "www.btvplus.bg"}
}

var reBTVPlusID = regexp.MustCompile(`/produkt/[^/?#]+/(\d+)/`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBTVPlusID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reBTVPlusID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID bTV Plus из %s", u)
	}
	apiURL := "https://btvplus.bg/lbin/v3/btvplus/player_config.php?media_id=" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("bTV Plus API: %w", err)
	}
	return ParsePlayerJSON(raw, m[1], u.String())
}

type btvPlayer struct {
	Info struct {
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"duration"`
		Poster      string  `json:"poster"`
		HLS         string  `json:"hls"`
		MP4         string  `json:"mp4"`
	} `json:"info"`
}

// ParsePlayerJSON разбирает JSON player_config.php bTV Plus.
func ParsePlayerJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var p btvPlayer
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("разбор JSON bTV Plus: %w", err)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       p.Info.Title,
		Description: p.Info.Description,
		Duration:    p.Info.Duration,
		Thumbnail:   p.Info.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "btvplus",
	}
	if p.Info.HLS != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: p.Info.HLS, ManifestURL: p.Info.HLS,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if p.Info.MP4 != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "mp4", URL: p.Info.MP4,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки bTV Plus %s не найдены", id)
	}
	return info, nil
}

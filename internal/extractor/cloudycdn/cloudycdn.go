// Package cloudycdn — экстрактор CloudyCDN (видеоинфраструктура) player.cloudycdn.services (1-to-1 аналог yt_dlp/extractor/cloudycdn.py).
package cloudycdn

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

func (e *Extractor) Name() string { return "cloudycdn" }

func (e *Extractor) Domains() []string {
	return []string{"player.cloudycdn.services", "cloudycdn.services"}
}

var reCloudyPath = regexp.MustCompile(`/player/([a-zA-Z0-9_-]+)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCloudyPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "cloudycdn"
	if m := reCloudyPath.FindStringSubmatch(u.Path); m != nil {
		id = m[2]
	}
	apiURL := fmt.Sprintf("https://player.cloudycdn.services/api/media/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("CloudyCDN: %w", err)
	}
	return ParseMediaJSON(raw, id, u.String())
}

type cloudyMedia struct {
	Title    string  `json:"title"`
	Duration float64 `json:"duration"`
	Poster   string  `json:"poster"`
	HLSURL   string  `json:"hls_url"`
	MP4URL   string  `json:"mp4_url"`
}

// ParseMediaJSON разбирает JSON-метаданные плеера CloudyCDN.
func ParseMediaJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var m cloudyMedia
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, fmt.Errorf("разбор JSON CloudyCDN: %w", err)
	}
	var formats []model.Format
	if m.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "cloudy-hls",
			URL:      m.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if m.MP4URL != "" {
		formats = append(formats, model.Format{
			ID:       "cloudy-mp4",
			URL:      m.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки CloudyCDN %s не найдены", id)
	}
	title := m.Title
	if title == "" {
		title = "CloudyCDN " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Duration:   m.Duration,
		Thumbnail:  m.Poster,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "cloudycdn",
		Formats:    formats,
	}, nil
}

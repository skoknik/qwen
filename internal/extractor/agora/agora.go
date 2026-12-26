// Package agora — экстрактор Agora (Польша: Wyborcza, Gazeta.pl, TokFM) agora.pl (1-to-1 аналог yt_dlp/extractor/agora.py).
package agora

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

func (e *Extractor) Name() string { return "agora" }

func (e *Extractor) Domains() []string {
	return []string{"wyborcza.pl", "gazeta.pl", "tokfm.pl", "sport.pl", "plotek.pl"}
}

var reAgoraPath = regexp.MustCompile(`/(\d+),(\d+),(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAgoraPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "agora"
	if m := reAgoraPath.FindStringSubmatch(u.Path); m != nil {
		id = m[3]
	}
	apiURL := fmt.Sprintf("https://m.gazeta.pl/api/video/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Agora: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type agoraVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	HLS         string  `json:"hls"`
	MP4         string  `json:"mp4"`
}

// ParseVideoJSON разбирает JSON-метаданные видео Agora.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v agoraVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Agora: %w", err)
	}
	var formats []model.Format
	if v.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "agora-hls",
			URL:      v.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if v.MP4 != "" {
		formats = append(formats, model.Format{
			ID:       "agora-mp4",
			URL:      v.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Agora %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "Agora " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "agora",
		Formats:     formats,
	}, nil
}

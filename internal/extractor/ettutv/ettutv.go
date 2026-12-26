// Package ettutv — экстрактор ETTU.tv (Европейский союз настольного тенниса) ettu.tv (1-to-1 аналог yt_dlp/extractor/ettutv.py).
package ettutv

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

func (e *Extractor) Name() string { return "ettutv" }

func (e *Extractor) Domains() []string {
	return []string{"ettu.tv", "www.ettu.tv"}
}

var reETTUPath = regexp.MustCompile(`/(?:en-int/)?playerpage/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reETTUPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "ettutv"
	if m := reETTUPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.ettu.tv/api/v1/stream/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("ETTU.tv: %w", err)
	}
	return ParseStreamJSON(raw, id, u.String())
}

type ettuStream struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hls_url"`
}

// ParseStreamJSON разбирает JSON-метаданные матча ETTU.tv.
func ParseStreamJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var s ettuStream
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return nil, fmt.Errorf("разбор JSON ETTU.tv: %w", err)
	}
	if s.HLSURL == "" {
		return nil, fmt.Errorf("HLS-поток ETTU.tv %s не найден", id)
	}
	title := s.Title
	if title == "" {
		title = "ETTU.tv " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: s.Description,
		Duration:    s.Duration,
		Thumbnail:   s.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "ettutv",
		Formats: []model.Format{{
			ID:       "ettu-hls",
			URL:      s.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

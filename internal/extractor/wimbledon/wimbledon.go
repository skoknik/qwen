// Package wimbledon — экстрактор Wimbledon wimbledon.com (1-to-1 аналог yt_dlp/extractor/wimbledon.py).
package wimbledon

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

func (e *Extractor) Name() string { return "wimbledon" }

func (e *Extractor) Domains() []string {
	return []string{"wimbledon.com", "www.wimbledon.com"}
}

var reWimbID = regexp.MustCompile(`/en_GB/video/media/(\d+)\.html`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reWimbID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reWimbID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Wimbledon из %s", u)
	}
	apiURL := "https://www.wimbledon.com/api/video/" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Wimbledon API: %w", err)
	}
	return ParseMediaJSON(raw, m[1], u.String())
}

type wimbMedia struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	HLSURL      string  `json:"hlsUrl"`
}

// ParseMediaJSON разбирает JSON видео wimbledon.com.
func ParseMediaJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var m wimbMedia
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("разбор JSON Wimbledon: %w", err)
	}
	id := m.ID
	if id == "" {
		id = fallbackID
	}
	if m.HLSURL == "" {
		return nil, fmt.Errorf("поток Wimbledon %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       m.Title,
		Description: m.Description,
		Duration:    m.Duration,
		Thumbnail:   m.Poster,
		Uploader:    "Wimbledon",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "wimbledon",
		Formats: []model.Format{{
			ID: "hls", URL: m.HLSURL, ManifestURL: m.HLSURL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		}},
	}, nil
}

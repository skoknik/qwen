// Package visir — экстрактор Vísir (Исландия) visir.is (1-to-1 аналог yt_dlp/extractor/visir.py).
package visir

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

func (e *Extractor) Name() string { return "visir" }

func (e *Extractor) Domains() []string {
	return []string{"visir.is", "www.visir.is"}
}

var reVisirPath = regexp.MustCompile(`/k/([a-f0-9-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reVisirPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "visir"
	if m := reVisirPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.visir.is/api/video/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Visir: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type visirVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	HLSURL      string  `json:"hlsUrl"`
}

// ParseVideoJSON разбирает JSON-метаданные клипа Vísir.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v visirVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Visir: %w", err)
	}
	if v.HLSURL == "" {
		return nil, fmt.Errorf("HLS-поток Visir %s не найден", id)
	}
	title := v.Title
	if title == "" {
		title = "Visir " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "visir",
		Formats: []model.Format{{
			ID:       "visir-hls",
			URL:      v.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

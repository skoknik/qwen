// Package locipo — экстрактор Locipo (Япония) locipo.jp (1-to-1 аналог yt_dlp/extractor/locipo.py).
package locipo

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

func (e *Extractor) Name() string { return "locipo" }

func (e *Extractor) Domains() []string {
	return []string{"locipo.jp", "www.locipo.jp"}
}

var reLocipoPath = regexp.MustCompile(`/creative/([0-9a-f-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reLocipoPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "locipo"
	if m := reLocipoPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://locipo.jp/api/creative/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Locipo: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type locipoVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hlsUrl"`
}

// ParseVideoJSON разбирает JSON-метаданные Locipo.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v locipoVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Locipo: %w", err)
	}
	if v.HLSURL == "" {
		return nil, fmt.Errorf("потоки Locipo %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "Locipo " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "locipo",
		Formats: []model.Format{
			{
				ID:       "locipo-hls",
				URL:      v.HLSURL,
				Ext:      "m3u8",
				Protocol: "m3u8_native",
				HasVideo: true,
				HasAudio: true,
				Quality:  11080,
			},
		},
	}, nil
}

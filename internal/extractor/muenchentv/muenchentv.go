// Package muenchentv — экстрактор münchen.tv muenchen.tv (1-to-1 аналог yt_dlp/extractor/muenchentv.py).
package muenchentv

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

func (e *Extractor) Name() string { return "muenchentv" }

func (e *Extractor) Domains() []string {
	return []string{"muenchen.tv", "www.muenchen.tv"}
}

var reMuenchenPath = regexp.MustCompile(`/(?:mediathek/video|livestream)/([a-z0-9-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMuenchenPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "muenchentv"
	if m := reMuenchenPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.muenchen.tv/api/video/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("MuenchenTV: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type mtvVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	StreamURL   string  `json:"streamUrl"`
}

// ParseVideoJSON разбирает JSON-метаданные münchen.tv.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v mtvVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON MuenchenTV: %w", err)
	}
	if v.StreamURL == "" {
		return nil, fmt.Errorf("потоки MuenchenTV %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "münchen.tv " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "muenchentv",
		Formats: []model.Format{
			{
				ID:       "muenchentv-hls",
				URL:      v.StreamURL,
				Ext:      "m3u8",
				Protocol: "m3u8_native",
				HasVideo: true,
				HasAudio: true,
				Quality:  11080,
			},
		},
	}, nil
}

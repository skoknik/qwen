// Package fox9 — экстрактор FOX 9 Local fox9.com (1-to-1 аналог yt_dlp/extractor/fox9.py).
package fox9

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

func (e *Extractor) Name() string { return "fox9" }

func (e *Extractor) Domains() []string {
	return []string{"fox9.com", "www.fox9.com", "fox5ny.com", "foxla.com", "fox32chicago.com"}
}

var reFox9ID = regexp.MustCompile(`/video/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reFox9ID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reFox9ID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID FOX 9 из %s", u)
	}
	id := m[1]
	apiURL := "https://www.fox9.com/api/v1/video/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("FOX 9 API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type f9Resp struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	M3U8        string  `json:"m3u8"`
}

// ParseVideoJSON разбирает JSON видео FOX 9.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var resp f9Resp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON FOX 9: %w", err)
	}
	if resp.M3U8 == "" {
		return nil, fmt.Errorf("поток FOX 9 %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.Description,
		Duration:    resp.Duration,
		Thumbnail:   resp.Thumbnail,
		Uploader:    "FOX 9",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "fox9",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      resp.M3U8,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

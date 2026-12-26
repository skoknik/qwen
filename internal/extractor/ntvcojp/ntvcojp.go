// Package ntvcojp — экстрактор Nippon TV cu.ntv.co.jp (1-to-1 аналог yt_dlp/extractor/ntvcojp.py).
package ntvcojp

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

func (e *Extractor) Name() string { return "ntvcojp" }

func (e *Extractor) Domains() []string {
	return []string{"cu.ntv.co.jp", "ntv.co.jp", "www.ntv.co.jp"}
}

var reNTVJPPath = regexp.MustCompile(`/([a-zA-Z0-9_-]+_\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNTVJPPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "ntvcojp"
	if m := reNTVJPPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := "https://cu.ntv.co.jp/api/v1/program/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("NTV JP API: %w", err)
	}
	return ParseProgramJSON(raw, id, u.String())
}

type ntvJPProgram struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	StreamURL   string  `json:"streamUrl"`
}

// ParseProgramJSON разбирает JSON выпуска Nippon TV.
func ParseProgramJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var p ntvJPProgram
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("разбор JSON NTV JP: %w", err)
	}
	if p.StreamURL == "" {
		return nil, fmt.Errorf("поток NTV JP %s не найден", id)
	}
	if p.ID != "" {
		id = p.ID
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       p.Title,
		Description: p.Description,
		Duration:    p.Duration,
		Thumbnail:   p.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "ntvcojp",
		Formats: []model.Format{{
			ID:       "ntvjp-hls",
			URL:      p.StreamURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

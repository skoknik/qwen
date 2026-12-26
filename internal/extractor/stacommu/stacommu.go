// Package stacommu — экстрактор Stacommu stacommu.jp (1-to-1 аналог yt_dlp/extractor/stacommu.py).
package stacommu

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

func (e *Extractor) Name() string { return "stacommu" }

func (e *Extractor) Domains() []string {
	return []string{"stacommu.jp", "www.stacommu.jp"}
}

var reStacommuID = regexp.MustCompile(`/(?:live|video)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reStacommuID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "stacommu"
	if m := reStacommuID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://stacommu.jp/api/v1/contents/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Stacommu: %w", err)
	}
	return ParseContentJSON(raw, id, u.String())
}

type stacommuContent struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hls_url"`
	IsLive      bool    `json:"is_live"`
}

// ParseContentJSON разбирает JSON-контент Stacommu.
func ParseContentJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var c stacommuContent
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		return nil, fmt.Errorf("разбор JSON Stacommu: %w", err)
	}
	if c.HLSURL == "" {
		return nil, fmt.Errorf("поток Stacommu %s не найден", id)
	}
	title := c.Title
	if title == "" {
		title = "Stacommu " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: c.Description,
		Duration:    c.Duration,
		Thumbnail:   c.Thumbnail,
		IsLive:      c.IsLive,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "stacommu",
		Formats: []model.Format{{
			ID:       "stacommu-hls",
			URL:      c.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

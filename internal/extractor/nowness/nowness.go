// Package nowness — экстрактор NOWNESS nowness.com (1-to-1 аналог yt_dlp/extractor/nowness.py).
package nowness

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

func (e *Extractor) Name() string { return "nowness" }

func (e *Extractor) Domains() []string {
	return []string{"nowness.com", "www.nowness.com", "cn.nowness.com"}
}

var reNownessSlug = regexp.MustCompile(`/(?:story|series/[^/]+|picks)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNownessSlug.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "nowness"
	if m := reNownessSlug.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := "https://api.nowness.com/api/post/getBySlug/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("NOWNESS API: %w", err)
	}
	return ParsePostJSON(raw, id, u.String())
}

type nownessPost struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"posterImage"`
	Media       []struct {
		StreamURL string `json:"streamUrl"`
		Height    int    `json:"height"`
	} `json:"media"`
}

// ParsePostJSON разбирает JSON фильма NOWNESS.
func ParsePostJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var p nownessPost
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("разбор JSON NOWNESS: %w", err)
	}
	if p.ID != "" {
		id = p.ID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       p.Title,
		Description: p.Description,
		Duration:    p.Duration,
		Thumbnail:   p.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "nowness",
	}
	for i, m := range p.Media {
		if m.StreamURL == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("nowness-%d", i),
			URL:      m.StreamURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			Height:   m.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + m.Height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки NOWNESS %s не найдены", id)
	}
	return info, nil
}

// Package epicon — экстрактор Epic On epicon.in (1-to-1 аналог yt_dlp/extractor/epicon.py).
package epicon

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

func (e *Extractor) Name() string { return "epicon" }

func (e *Extractor) Domains() []string {
	return []string{"epicon.in", "www.epicon.in"}
}

var reEpiconPath = regexp.MustCompile(`/(?:movies|documentaries|tv-shows|short-films)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reEpiconPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "epicon"
	if m := reEpiconPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.epicon.in/api/content/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("EpicOn: %w", err)
	}
	return ParseContentJSON(raw, id, u.String())
}

type epiconContent struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	StreamURL   string  `json:"stream_url"`
}

// ParseContentJSON разбирает JSON-карточку видео Epic On.
func ParseContentJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var c epiconContent
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		return nil, fmt.Errorf("разбор JSON EpicOn: %w", err)
	}
	if c.StreamURL == "" {
		return nil, fmt.Errorf("поток EpicOn %s не найден", id)
	}
	title := c.Title
	if title == "" {
		title = "EpicOn " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: c.Description,
		Duration:    c.Duration,
		Thumbnail:   c.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "epicon",
		Formats: []model.Format{{
			ID:       "epicon-hls",
			URL:      c.StreamURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

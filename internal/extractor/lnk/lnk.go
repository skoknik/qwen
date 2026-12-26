// Package lnk — экстрактор LNK Lithuania lnk.lt (1-to-1 аналог yt_dlp/extractor/lnk.py).
package lnk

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

func (e *Extractor) Name() string { return "lnk" }

func (e *Extractor) Domains() []string {
	return []string{"lnk.lt", "www.lnk.lt"}
}

var reLnkID = regexp.MustCompile(`/video/[^/]+/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reLnkID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "lnk"
	if m := reLnkID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://lnk.lt/api/video/video-config/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("LNK: %w", err)
	}
	return ParseConfigJSON(raw, id, u.String())
}

type lnkConfig struct {
	VideoInfo struct {
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"duration"`
		Poster      string  `json:"posterImage"`
		VideoURL    string  `json:"videoUrl"`
	} `json:"videoInfo"`
}

// ParseConfigJSON разбирает JSON-конфигурацию плеера LNK.lt.
func ParseConfigJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var c lnkConfig
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		return nil, fmt.Errorf("разбор JSON LNK: %w", err)
	}
	if c.VideoInfo.VideoURL == "" {
		return nil, fmt.Errorf("потоки LNK %s не найдены", id)
	}
	title := c.VideoInfo.Title
	if title == "" {
		title = "LNK " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: c.VideoInfo.Description,
		Duration:    c.VideoInfo.Duration,
		Thumbnail:   c.VideoInfo.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "lnk",
		Formats: []model.Format{{
			ID:       "lnk-hls",
			URL:      c.VideoInfo.VideoURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

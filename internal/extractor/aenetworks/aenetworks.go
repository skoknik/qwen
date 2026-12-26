// Package aenetworks — экстрактор A+E Networks (A&E, History, Lifetime, FYI) (1-to-1 аналог yt_dlp/extractor/aenetworks.py).
package aenetworks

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

func (e *Extractor) Name() string { return "aenetworks" }

func (e *Extractor) Domains() []string {
	return []string{
		"aetv.com", "www.aetv.com",
		"history.com", "www.history.com",
		"mylifetime.com", "www.mylifetime.com",
		"fyi.tv", "www.fyi.tv",
	}
}

var reAEPath = regexp.MustCompile(`/shows/[^/?#]+/(?:season-\d+/episode-\d+|videos/[^/?#]+)`)
var reAEMedia = regexp.MustCompile(`media_url["']?\s*[:=]\s*["'](https?://[^"']+)["']`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAEPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	if !reAEPath.MatchString(u.Path) {
		return nil, fmt.Errorf("не удалось распознать URL A+E Networks: %s", u)
	}
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка A+E Networks: %w", err)
	}
	mm := reAEMedia.FindSubmatch(page)
	if mm == nil {
		return nil, fmt.Errorf("media_url A+E Networks не найден")
	}
	raw, err := opts.Client.GetContext(ctx, string(mm[1]), nil)
	if err != nil {
		return nil, fmt.Errorf("A+E Networks media API: %w", err)
	}
	return ParseFeedJSON(raw, u.Path, u.String())
}

type aeFeed struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	HLSURL      string  `json:"hlsUrl"`
}

// ParseFeedJSON разбирает JSON фида A+E Networks.
func ParseFeedJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp aeFeed
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON A+E Networks: %w", err)
	}
	id := resp.ID
	if id == "" {
		id = fallbackID
	}
	if resp.HLSURL == "" {
		return nil, fmt.Errorf("поток A+E Networks %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.Description,
		Duration:    resp.Duration,
		Uploader:    "A+E Networks",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "aenetworks",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      resp.HLSURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

// Package zan — экстрактор Z-aN Live zan-live.com (1-to-1 аналог yt_dlp/extractor/zan.py).
package zan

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

func (e *Extractor) Name() string { return "zan" }

func (e *Extractor) Domains() []string {
	return []string{"zan-live.com", "www.zan-live.com"}
}

var reZanID = regexp.MustCompile(`/live/play/(\d+)/(\d+)|/live/detail/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reZanID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "zan"
	if m := reZanID.FindStringSubmatch(u.Path); m != nil {
		if m[2] != "" {
			id = m[2]
		} else if m[3] != "" {
			id = m[3]
		}
	}
	apiURL := fmt.Sprintf("https://www.zan-live.com/api/live/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Z-aN: %w", err)
	}
	return ParseLiveJSON(raw, id, u.String())
}

type zanLive struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hls_url"`
	IsLive      bool    `json:"is_live"`
}

// ParseLiveJSON разбирает JSON-концерт Z-aN Live.
func ParseLiveJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var z zanLive
	if err := json.Unmarshal([]byte(raw), &z); err != nil {
		return nil, fmt.Errorf("разбор JSON Z-aN: %w", err)
	}
	if z.HLSURL == "" {
		return nil, fmt.Errorf("поток Z-aN %s не найден", id)
	}
	title := z.Title
	if title == "" {
		title = "Z-aN " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: z.Description,
		Duration:    z.Duration,
		Thumbnail:   z.Thumbnail,
		IsLive:      z.IsLive,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "zan",
		Formats: []model.Format{{
			ID:       "zan-hls",
			URL:      z.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

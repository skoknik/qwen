// Package crowdbunker — экстрактор CrowdBunker crowdbunker.com (1-to-1 аналог yt_dlp/extractor/crowdbunker.py).
package crowdbunker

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

func (e *Extractor) Name() string { return "crowdbunker" }

func (e *Extractor) Domains() []string {
	return []string{"crowdbunker.com", "www.crowdbunker.com"}
}

var reCBPath = regexp.MustCompile(`/v/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCBPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "crowdbunker"
	if m := reCBPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://api.divulg.org/v1/videos/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("CrowdBunker: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type cbVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumb       string  `json:"thumbnailUrl"`
	Channel     struct {
		Name string `json:"name"`
	} `json:"channel"`
	HLSURL string `json:"hlsUrl"`
}

// ParseVideoJSON разбирает JSON-метаданные видео CrowdBunker.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v cbVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON CrowdBunker: %w", err)
	}
	if v.HLSURL == "" {
		return nil, fmt.Errorf("HLS-поток CrowdBunker %s не найден", id)
	}
	title := v.Title
	if title == "" {
		title = "CrowdBunker " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Uploader:    v.Channel.Name,
		Duration:    v.Duration,
		Thumbnail:   v.Thumb,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "crowdbunker",
		Formats: []model.Format{{
			ID:       "cb-hls",
			URL:      v.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

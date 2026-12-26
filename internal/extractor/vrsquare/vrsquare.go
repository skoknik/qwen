// Package vrsquare — экстрактор VR SQUARE livr.jp (1-to-1 аналог yt_dlp/extractor/vrsquare.py).
package vrsquare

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

func (e *Extractor) Name() string { return "vrsquare" }

func (e *Extractor) Domains() []string {
	return []string{"livr.jp", "www.livr.jp"}
}

var reVRSquareID = regexp.MustCompile(`/contents/(P\d+)|/live/(L\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reVRSquareID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "vrsquare"
	if m := reVRSquareID.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	apiURL := fmt.Sprintf("https://livr.jp/api/v1/contents/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("VR SQUARE: %w", err)
	}
	return ParseContentJSON(raw, id, u.String())
}

type vrSquareContent struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hls_url"`
	IsLive      bool    `json:"is_live"`
}

// ParseContentJSON разбирает JSON-контент VR SQUARE.
func ParseContentJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var c vrSquareContent
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		return nil, fmt.Errorf("разбор JSON VR SQUARE: %w", err)
	}
	if c.HLSURL == "" {
		return nil, fmt.Errorf("поток VR SQUARE %s не найден", id)
	}
	title := c.Title
	if title == "" {
		title = "VR SQUARE " + id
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
		Extractor:   "vrsquare",
		Formats: []model.Format{{
			ID:       "vrsquare-hls",
			URL:      c.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  12160,
		}},
	}, nil
}

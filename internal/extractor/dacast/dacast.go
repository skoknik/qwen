// Package dacast — экстрактор Dacast dacast.com (1-to-1 аналог yt_dlp/extractor/dacast.py).
package dacast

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

func (e *Extractor) Name() string { return "dacast" }

func (e *Extractor) Domains() []string {
	return []string{"iframe.dacast.com", "dacast.com", "www.dacast.com"}
}

var reDacastID = regexp.MustCompile(`/(?:vod|live|playlist)/([0-9a-f-]{8,}/[0-9a-f-]{8,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDacastID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reDacastID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Dacast из %s", u)
	}
	id := m[1]
	apiURL := "https://playback.dacast.com/content/access?contentId=" + url.QueryEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Dacast API: %w", err)
	}
	return ParseAccessJSON(raw, id, u.String())
}

type dacastResp struct {
	HLS         string `json:"hls"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

// ParseAccessJSON разбирает JSON playback access API Dacast.
func ParseAccessJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var resp dacastResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Dacast: %w", err)
	}
	if resp.HLS == "" {
		return nil, fmt.Errorf("поток Dacast %s не найден", id)
	}
	title := resp.Title
	if title == "" {
		title = "Dacast " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: resp.Description,
		Uploader:    "Dacast",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "dacast",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      resp.HLS,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

// Package lrt — экстрактор LRT (Литовское радио и ТВ) lrt.lt (1-to-1 аналог yt_dlp/extractor/lrt.py).
package lrt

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

func (e *Extractor) Name() string { return "lrt" }

func (e *Extractor) Domains() []string {
	return []string{"lrt.lt", "www.lrt.lt"}
}

var reLRTID = regexp.MustCompile(`/(?:mediateka/irasas|naujienos/[^/]+/\d+)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reLRTID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reLRTID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID LRT из %s", u)
	}
	id := m[1]
	apiURL := "https://www.lrt.lt/servisai/stream_url/vod/media_info/?url=" + url.QueryEscape(u.Path)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("LRT API: %w", err)
	}
	return ParseMediaJSON(raw, id, u.String())
}

type lrtMediaResp struct {
	Title        string `json:"title"`
	Content      string `json:"content"`
	PlaylistItem struct {
		File     string  `json:"file"`
		Image    string  `json:"image"`
		Duration float64 `json:"duration"`
		Title    string  `json:"title"`
	} `json:"playlist_item"`
}

// ParseMediaJSON разбирает ответ media_info API LRT.lt.
func ParseMediaJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var resp lrtMediaResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON LRT: %w", err)
	}
	streamURL := resp.PlaylistItem.File
	if streamURL == "" {
		return nil, fmt.Errorf("поток LRT %s не найден", id)
	}
	title := resp.Title
	if title == "" {
		title = resp.PlaylistItem.Title
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: resp.Content,
		Duration:    resp.PlaylistItem.Duration,
		Thumbnail:   resp.PlaylistItem.Image,
		Uploader:    "LRT",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "lrt",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      streamURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

// Package mirrativ — экстрактор Mirrativ mirrativ.com (1-to-1 аналог yt_dlp/extractor/mirrativ.py).
package mirrativ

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

func (e *Extractor) Name() string { return "mirrativ" }

func (e *Extractor) Domains() []string {
	return []string{"mirrativ.com", "www.mirrativ.com"}
}

var reMirrativID = regexp.MustCompile(`/live/([A-Za-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMirrativID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reMirrativID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Mirrativ из %s", u)
	}
	id := m[1]
	apiURL := "https://www.mirrativ.com/api/live/live?live_id=" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Mirrativ API: %w", err)
	}
	return ParseLiveJSON(raw, id, u.String())
}

type mirrativResp struct {
	LiveID       string `json:"live_id"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	ImageURL     string `json:"image_url"`
	IsLive       int    `json:"is_live"`
	StreamingHLS string `json:"streaming_url_hls"`
	ArchiveHLS   string `json:"archive_url_hls"`
	Owner        struct {
		Name string `json:"name"`
	} `json:"owner"`
}

// ParseLiveJSON разбирает JSON трансляции/архива Mirrativ.
func ParseLiveJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp mirrativResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Mirrativ: %w", err)
	}
	id := resp.LiveID
	if id == "" {
		id = fallbackID
	}
	hls := resp.StreamingHLS
	if hls == "" {
		hls = resp.ArchiveHLS
	}
	if hls == "" {
		return nil, fmt.Errorf("HLS-поток Mirrativ %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.Description,
		Thumbnail:   resp.ImageURL,
		Uploader:    resp.Owner.Name,
		IsLive:      resp.IsLive == 1,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "mirrativ",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      hls,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}

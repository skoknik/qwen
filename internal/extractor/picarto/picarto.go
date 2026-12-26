// Package picarto — экстрактор Picarto picarto.tv (1-to-1 аналог yt_dlp/extractor/picarto.py).
package picarto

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

func (e *Extractor) Name() string { return "picarto" }

func (e *Extractor) Domains() []string {
	return []string{"picarto.tv", "www.picarto.tv"}
}

var rePicartoChannel = regexp.MustCompile(`^/([A-Za-z0-9_-]+)(?:/videos/(\d+))?`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePicartoChannel.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := rePicartoChannel.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь канал Picarto из %s", u)
	}
	channel := m[1]
	apiURL := "https://ptvintern.picarto.tv/api/channel/detail/" + channel
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Picarto API: %w", err)
	}
	return ParseChannelJSON(raw, channel, u.String())
}

type picartoResp struct {
	Channel struct {
		Name   string `json:"name"`
		Title  string `json:"title"`
		Online bool   `json:"online"`
		Avatar string `json:"avatar"`
	} `json:"channel"`
	StreamURL string `json:"streamUrl"`
}

// ParseChannelJSON разбирает JSON канала Picarto.
func ParseChannelJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp picartoResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Picarto: %w", err)
	}
	ch := resp.Channel
	id := ch.Name
	if id == "" {
		id = fallbackID
	}
	hls := resp.StreamURL
	if hls == "" && ch.Online {
		hls = "https://edge1-us-west.picarto.tv/stream/hls/golive+" + id + "/index.m3u8"
	}
	if hls == "" {
		return nil, fmt.Errorf("поток Picarto %s не активен", id)
	}
	title := ch.Title
	if title == "" {
		title = id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   id,
		Thumbnail:  ch.Avatar,
		IsLive:     ch.Online,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "picarto",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      hls,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

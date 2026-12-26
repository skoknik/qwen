// Package mixlr — экстрактор Mixlr mixlr.com (1-to-1 аналог yt_dlp/extractor/mixlr.py).
package mixlr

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

func (e *Extractor) Name() string { return "mixlr" }

func (e *Extractor) Domains() []string {
	return []string{"mixlr.com", "www.mixlr.com"}
}

var reMixlrChannel = regexp.MustCompile(`^/([a-zA-Z0-9_-]+)(?:/events/([a-zA-Z0-9_-]+))?/?$`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMixlrChannel.MatchString(u.Path) && u.Path != "/"
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reMixlrChannel.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь канал Mixlr из %s", u)
	}
	channel := m[1]
	apiURL := "https://api.mixlr.com/v3/channel_view/" + url.PathEscape(channel)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Mixlr API: %w", err)
	}
	return ParseChannelJSON(raw, channel, u.String())
}

type mixlrChannelResp struct {
	Data struct {
		ID         string `json:"id"`
		Attributes struct {
			Title       string `json:"title"`
			Description string `json:"description"`
			IsLive      bool   `json:"is_live"`
			HLSURL      string `json:"hls_url"`
			ArtworkURL  string `json:"artwork_url"`
		} `json:"attributes"`
	} `json:"data"`
}

// ParseChannelJSON разбирает JSON api.mixlr.com/v3/channel_view/<channel>.
func ParseChannelJSON(data []byte, channel, pageURL string) (*model.VideoInfo, error) {
	var resp mixlrChannelResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Mixlr: %w", err)
	}
	attr := resp.Data.Attributes
	if attr.HLSURL == "" {
		return nil, fmt.Errorf("прямой поток Mixlr %s не найден", channel)
	}
	id := resp.Data.ID
	if id == "" {
		id = channel
	}
	title := attr.Title
	if title == "" {
		title = channel
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: attr.Description,
		Uploader:    channel,
		IsLive:      attr.IsLive,
		Thumbnail:   attr.ArtworkURL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "mixlr",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      attr.HLSURL,
			Ext:      "m4a",
			Protocol: "m3u8",
			HasVideo: false,
			HasAudio: true,
			Quality:  128,
		}},
	}, nil
}

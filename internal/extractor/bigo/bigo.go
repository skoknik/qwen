// Package bigo — экстрактор Bigo Live bigo.tv (1-to-1 аналог yt_dlp/extractor/bigo.py).
package bigo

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

func (e *Extractor) Name() string { return "bigo" }

func (e *Extractor) Domains() []string {
	return []string{"bigo.tv", "www.bigo.tv"}
}

var reBigoID = regexp.MustCompile(`^/(?:[a-z]{2}/)?(\d+)(?:/|$)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBigoID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reBigoID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Bigo Live из %s", u)
	}
	id := m[1]
	apiURL := "https://ta.bigo.tv/official_website/studio/getInternalStudioInfo?siteId=" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Bigo Live API: %w", err)
	}
	return ParseStudioJSON(raw, id, u.String())
}

type bigoResp struct {
	Data struct {
		RoomTopic string `json:"room_topic"`
		NickName  string `json:"nick_name"`
		Alive     int    `json:"alive"`
		HLSURL    string `json:"hls_src"`
		Snapshot  string `json:"snapshot"`
	} `json:"data"`
}

// ParseStudioJSON разбирает JSON комнаты Bigo Live.
func ParseStudioJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var resp bigoResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Bigo Live: %w", err)
	}
	d := resp.Data
	if d.HLSURL == "" {
		return nil, fmt.Errorf("поток Bigo Live %s не найден", id)
	}
	title := d.RoomTopic
	if title == "" {
		title = d.NickName
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   d.NickName,
		Thumbnail:  d.Snapshot,
		IsLive:     d.Alive == 1,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "bigo",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      d.HLSURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

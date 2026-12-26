// Package whowatch — экстрактор Whowatch whowatch.tv (1-to-1 аналог yt_dlp/extractor/whowatch.py).
package whowatch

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

func (e *Extractor) Name() string { return "whowatch" }

func (e *Extractor) Domains() []string {
	return []string{"whowatch.tv", "www.whowatch.tv"}
}

var reWWID = regexp.MustCompile(`/viewer/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reWWID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reWWID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Whowatch из %s", u)
	}
	id := m[1]
	apiURL := "https://api.whowatch.tv/lives/" + id + "/play"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Whowatch API: %w", err)
	}
	return ParsePlayJSON(raw, id, u.String())
}

type wwResp struct {
	Live struct {
		ID         int64  `json:"id"`
		Title      string `json:"title"`
		LiveStatus string `json:"live_status"`
		User       struct {
			Name string `json:"name"`
		} `json:"user"`
	} `json:"live"`
	HLSURL string `json:"hls_url"`
}

// ParsePlayJSON разбирает JSON трансляции Whowatch.
func ParsePlayJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp wwResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Whowatch: %w", err)
	}
	id := fallbackID
	if resp.Live.ID > 0 {
		id = fmt.Sprintf("%d", resp.Live.ID)
	}
	if resp.HLSURL == "" {
		return nil, fmt.Errorf("поток Whowatch %s не найден", id)
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      resp.Live.Title,
		Uploader:   resp.Live.User.Name,
		IsLive:     resp.Live.LiveStatus == "PUBLISHING",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "whowatch",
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

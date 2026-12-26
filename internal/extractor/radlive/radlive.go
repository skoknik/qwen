// Package radlive — экстрактор RadLive radlive.jp (1-to-1 аналог yt_dlp/extractor/radlive.py).
package radlive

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

func (e *Extractor) Name() string { return "radlive" }

func (e *Extractor) Domains() []string {
	return []string{"radlive.jp", "www.radlive.jp"}
}

var reRadLiveID = regexp.MustCompile(`/channels/([^/?#]+)/videos/(\d+)|/live/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRadLiveID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "radlive"
	if m := reRadLiveID.FindStringSubmatch(u.Path); m != nil {
		if m[2] != "" {
			id = m[2]
		} else if m[3] != "" {
			id = m[3]
		}
	}
	apiURL := fmt.Sprintf("https://radlive.jp/api/v1/videos/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("RadLive: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type radLiveVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hls_url"`
	IsLive      bool    `json:"is_live"`
}

// ParseVideoJSON разбирает JSON-видео RadLive.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v radLiveVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON RadLive: %w", err)
	}
	if v.HLSURL == "" {
		return nil, fmt.Errorf("поток RadLive %s не найден", id)
	}
	title := v.Title
	if title == "" {
		title = "RadLive " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		IsLive:      v.IsLive,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "radlive",
		Formats: []model.Format{{
			ID:       "radlive-hls",
			URL:      v.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}

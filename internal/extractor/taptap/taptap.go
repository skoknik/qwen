// Package taptap — экстрактор TapTap taptap.cn / taptap.io (1-to-1 аналог yt_dlp/extractor/taptap.py).
package taptap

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

func (e *Extractor) Name() string { return "taptap" }

func (e *Extractor) Domains() []string {
	return []string{"taptap.cn", "www.taptap.cn", "taptap.io", "www.taptap.io"}
}

var reTapTapID = regexp.MustCompile(`/(?:app|moment|video)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTapTapID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "taptap"
	if m := reTapTapID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.taptap.cn/webapiv2/video/v1/detail?id=%s", url.QueryEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("TapTap: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type tapTapResp struct {
	Data struct {
		Title    string  `json:"title"`
		Duration float64 `json:"duration"`
		Cover    string  `json:"cover"`
		PlayURL  string  `json:"play_url"`
		HLSURL   string  `json:"hls_url"`
	} `json:"data"`
}

// ParseVideoJSON разбирает JSON-метаданные видео TapTap.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var r tapTapResp
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		return nil, fmt.Errorf("разбор JSON TapTap: %w", err)
	}
	var formats []model.Format
	if r.Data.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "taptap-hls",
			URL:      r.Data.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if r.Data.PlayURL != "" {
		formats = append(formats, model.Format{
			ID:       "taptap-mp4",
			URL:      r.Data.PlayURL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки TapTap %s не найдены", id)
	}
	title := r.Data.Title
	if title == "" {
		title = "TapTap " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Duration:   r.Data.Duration,
		Thumbnail:  r.Data.Cover,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "taptap",
		Formats:    formats,
	}, nil
}

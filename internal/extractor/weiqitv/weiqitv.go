// Package weiqitv — экстрактор WeiqiTV weiqitv.com (1-to-1 аналог yt_dlp/extractor/weiqitv.py).
package weiqitv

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

func (e *Extractor) Name() string { return "weiqitv" }

func (e *Extractor) Domains() []string {
	return []string{"weiqitv.com", "www.weiqitv.com"}
}

var reWeiqiID = regexp.MustCompile(`/index/live_back/videoId/([a-f0-9]+)|/video/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reWeiqiID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "weiqitv"
	if m := reWeiqiID.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	apiURL := fmt.Sprintf("https://www.weiqitv.com/api/video/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("WeiqiTV: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type weiqiVideo struct {
	Title     string  `json:"title"`
	Duration  float64 `json:"duration"`
	Thumbnail string  `json:"thumbnail"`
	HLSURL    string  `json:"hls_url"`
	MP4URL    string  `json:"mp4_url"`
}

// ParseVideoJSON разбирает JSON-метаданные видео WeiqiTV.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v weiqiVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON WeiqiTV: %w", err)
	}
	var formats []model.Format
	if v.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "weiqitv-hls",
			URL:      v.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if v.MP4URL != "" {
		formats = append(formats, model.Format{
			ID:       "weiqitv-mp4",
			URL:      v.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки WeiqiTV %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "WeiqiTV " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Duration:   v.Duration,
		Thumbnail:  v.Thumbnail,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "weiqitv",
		Formats:    formats,
	}, nil
}

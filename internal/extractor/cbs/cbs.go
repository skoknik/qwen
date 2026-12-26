// Package cbs — экстрактор CBS cbs.com (1-to-1 аналог yt_dlp/extractor/cbs.py).
package cbs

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

func (e *Extractor) Name() string { return "cbs" }

func (e *Extractor) Domains() []string {
	return []string{"cbs.com", "paramountplus.com"}
}

var (
	reCBSVideo = regexp.MustCompile(`/shows/[^/]+/video/([A-Za-z0-9_-]+)`)
	reCBSID    = regexp.MustCompile(`"contentId"\s*:\s*"([A-Za-z0-9_-]+)"`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCBSVideo.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reCBSVideo.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID видео CBS из %s", u)
	}
	vid := m[1]
	apiURL := "https://www.cbs.com/shows/xhr/video/" + vid + "/"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("CBS XHR API: %w", err)
	}
	return ParseVideoJSON(raw, vid, u.String())
}

type cbsVideo struct {
	ContentID   string `json:"contentId"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Duration    int    `json:"duration"`
	Thumbnail   string `json:"thumbnail"`
	Streaming   struct {
		HLS  string `json:"hls"`
		DASH string `json:"dash"`
	} `json:"streaming"`
}

// ParseVideoJSON разбирает JSON-метаданные эпизода CBS.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var v cbsVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON CBS: %w", err)
	}
	id := v.ContentID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    float64(v.Duration),
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "cbs",
	}
	if v.Streaming.HLS != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      v.Streaming.HLS,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if v.Streaming.DASH != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "dash",
			URL:      v.Streaming.DASH,
			Ext:      "mp4",
			Protocol: "dash",
			HasVideo: true,
			HasAudio: true,
			Quality:  11000,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки CBS %s не найдены", id)
	}
	return info, nil
}

// Package puhutv — экстрактор PuhuTV (Турция) puhutv.com (1-to-1 аналог yt_dlp/extractor/puhutv.py).
package puhutv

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

func (e *Extractor) Name() string { return "puhutv" }

func (e *Extractor) Domains() []string {
	return []string{"puhutv.com", "www.puhutv.com"}
}

var rePuhuPath = regexp.MustCompile(`^/([^/?#]+)-izle$`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePuhuPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := rePuhuPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug PuhuTV из %s", u)
	}
	apiURL := "https://dygvideo.dygdigital.com/api/video_info?PublisherId=29&ReferenceId=" + url.QueryEscape(m[1])
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("PuhuTV API: %w", err)
	}
	return ParseVideoJSON(raw, m[1], u.String())
}

type puhuResp struct {
	Data struct {
		Title    string  `json:"title"`
		Duration float64 `json:"duration"`
		Flavors  struct {
			HLS string `json:"hls"`
			MP4 string `json:"mp4"`
		} `json:"flavors"`
	} `json:"data"`
}

// ParseVideoJSON разбирает JSON dygvideo.dygdigital.com для PuhuTV.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var r puhuResp
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON PuhuTV: %w", err)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      r.Data.Title,
		Duration:   r.Data.Duration,
		Uploader:   "PuhuTV",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "puhutv",
	}
	if r.Data.Flavors.HLS != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: r.Data.Flavors.HLS, ManifestURL: r.Data.Flavors.HLS,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if r.Data.Flavors.MP4 != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "mp4", URL: r.Data.Flavors.MP4,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки PuhuTV %s не найдены", id)
	}
	return info, nil
}

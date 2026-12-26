// Package mbn — экстрактор MBN (Корея) mbn.co.kr / mbn.mk.co.kr (1-to-1 аналог yt_dlp/extractor/mbn.py).
package mbn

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

func (e *Extractor) Name() string { return "mbn" }

func (e *Extractor) Domains() []string {
	return []string{"mbn.co.kr", "www.mbn.co.kr", "mbn.mk.co.kr"}
}

var reMBNPath = regexp.MustCompile(`/(?:vod|news|pages/vod)/(?:vod_view|newsView)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMBNPath.MatchString(u.Path) || u.Query().Get("vod_id") != "" || u.Query().Get("bcast_seq_no") != ""
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("vod_id")
	if id == "" {
		id = u.Query().Get("bcast_seq_no")
	}
	if id == "" {
		id = "mbn"
	}
	apiURL := fmt.Sprintf("https://www.mbn.co.kr/api/vod/%s.json", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("MBN: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type mbnVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLS         string  `json:"hls"`
	MP4         string  `json:"mp4"`
}

// ParseVideoJSON разбирает JSON-метаданные MBN Korea.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v mbnVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON MBN: %w", err)
	}
	var formats []model.Format
	if v.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "mbn-hls",
			URL:      v.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if v.MP4 != "" {
		formats = append(formats, model.Format{
			ID:       "mbn-mp4",
			URL:      v.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки MBN %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "MBN " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "mbn",
		Formats:     formats,
	}, nil
}

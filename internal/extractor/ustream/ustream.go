// Package ustream — экстрактор IBM Video Streaming / Ustream video.ibm.com (1-to-1 аналог yt_dlp/extractor/ustream.py).
package ustream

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

func (e *Extractor) Name() string { return "ustream" }

func (e *Extractor) Domains() []string {
	return []string{"ustream.tv", "www.ustream.tv", "video.ibm.com"}
}

var reUSID = regexp.MustCompile(`/(?:recorded|channel|embed/recorded)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reUSID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reUSID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Ustream из %s", u)
	}
	id := m[1]
	apiURL := "https://api.ustream.tv/videos/" + id + ".json"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Ustream API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type usResp struct {
	Video struct {
		ID          string  `json:"id"`
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Length      float64 `json:"length"`
		Thumbnail   struct {
			Default string `json:"default"`
		} `json:"thumbnail"`
		MediaURLs struct {
			HLS string `json:"hls"`
			FLV string `json:"flv"`
		} `json:"media_urls"`
	} `json:"video"`
}

// ParseVideoJSON разбирает JSON видео Ustream / IBM Video Streaming.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp usResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Ustream: %w", err)
	}
	v := resp.Video
	id := v.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    v.Length,
		Thumbnail:   v.Thumbnail.Default,
		Uploader:    "IBM Video Streaming",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "ustream",
	}
	if v.MediaURLs.HLS != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      v.MediaURLs.HLS,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if v.MediaURLs.FLV != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "flv",
			URL:      v.MediaURLs.FLV,
			Ext:      "flv",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10480,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Ustream %s не найдены", id)
	}
	return info, nil
}

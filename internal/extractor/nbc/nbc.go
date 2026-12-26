// Package nbc — экстрактор NBC nbc.com (1-to-1 аналог yt_dlp/extractor/nbc.py).
package nbc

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

func (e *Extractor) Name() string { return "nbc" }

func (e *Extractor) Domains() []string {
	return []string{"nbc.com", "nbcnews.com", "msnbc.com"}
}

var reNBCVideo = regexp.MustCompile(`/video/[^/]+/(\d+)|/watch/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNBCVideo.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reNBCVideo.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID NBC из %s", u)
	}
	id := m[1]
	if id == "" {
		id = m[2]
	}
	apiURL := "https://friendship.nbc.co/v2/graphql?extensions=%7B%7D&variables=%7B%22id%22:%22" + url.QueryEscape(id) + "%22%7D"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("NBC GraphQL API: %w", err)
	}
	return ParseMetadata(raw, id, u.String())
}

type nbcPayload struct {
	Data struct {
		Video struct {
			ID          string `json:"id"`
			Title       string `json:"title"`
			Description string `json:"description"`
			Duration    int    `json:"duration"`
			Thumbnail   string `json:"image"`
			HLS         string `json:"hls"`
			MP4         string `json:"mp4"`
		} `json:"video"`
	} `json:"data"`
}

// ParseMetadata разбирает JSON-метаданные видео NBC.
func ParseMetadata(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var p nbcPayload
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("разбор JSON NBC: %w", err)
	}
	v := p.Data.Video
	id := v.ID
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
		Extractor:   "nbc",
	}
	if v.HLS != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      v.HLS,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if v.MP4 != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "mp4",
			URL:      v.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки NBC %s не найдены", id)
	}
	return info, nil
}

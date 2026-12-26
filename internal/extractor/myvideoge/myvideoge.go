// Package myvideoge — экстрактор MyVideo.ge myvideo.ge (1-to-1 аналог yt_dlp/extractor/myvideoge.py).
package myvideoge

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

func (e *Extractor) Name() string { return "myvideoge" }

func (e *Extractor) Domains() []string {
	return []string{"myvideo.ge", "www.myvideo.ge", "embed.myvideo.ge"}
}

var reMyVideoID = regexp.MustCompile(`/v/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMyVideoID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "myvideoge"
	if m := reMyVideoID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.myvideo.ge/api/video/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("MyVideoGe: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type mvVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Author      string  `json:"author"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLS         string  `json:"hls"`
	MP4         string  `json:"mp4"`
}

// ParseVideoJSON разбирает JSON-метаданные ролика MyVideo.ge.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v mvVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON MyVideoGe: %w", err)
	}
	var formats []model.Format
	if v.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "mvge-hls",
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
			ID:       "mvge-mp4",
			URL:      v.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки MyVideoGe %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "MyVideo.ge " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Uploader:    v.Author,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "myvideoge",
		Formats:     formats,
	}, nil
}

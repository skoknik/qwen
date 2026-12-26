// Package buzzfeed — экстрактор BuzzFeed buzzfeed.com (1-to-1 аналог yt_dlp/extractor/buzzfeed.py).
package buzzfeed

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

func (e *Extractor) Name() string { return "buzzfeed" }

func (e *Extractor) Domains() []string {
	return []string{"buzzfeed.com", "www.buzzfeed.com", "buzzfeednews.com"}
}

var reBFPath = regexp.MustCompile(`/[a-zA-Z0-9_-]+/[a-zA-Z0-9_-]+`)
var reBFVideo = regexp.MustCompile(`data-video-info=["'](\{[^"']+\})["']`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBFPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка BuzzFeed: %w", err)
	}
	m := reBFVideo.FindSubmatch(page)
	if m == nil {
		return nil, fmt.Errorf("видео BuzzFeed не найдено на %s", u)
	}
	return ParseVideoJSON(m[1], u.Path, u.String())
}

type bfVideo struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	MP4URL      string  `json:"mp4_url"`
	HLSURL      string  `json:"hls_url"`
}

// ParseVideoJSON разбирает JSON видео BuzzFeed.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var v bfVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON BuzzFeed: %w", err)
	}
	id := v.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		Uploader:    "BuzzFeed",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "buzzfeed",
	}
	if v.HLSURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      v.HLSURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if v.MP4URL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "mp4",
			URL:      v.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки BuzzFeed %s не найдены", id)
	}
	return info, nil
}

// Package amazon — экстрактор видео Amazon Reviews & MiniTV (1-to-1 аналог yt_dlp/extractor/amazon.py).
package amazon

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

func (e *Extractor) Name() string { return "amazon" }

func (e *Extractor) Domains() []string {
	return []string{"amazon.com", "www.amazon.com", "amazon.co.uk", "www.amazon.co.uk", "amazon.de", "amazon.in"}
}

var reAmazonID = regexp.MustCompile(`/(?:dp|gp/video/detail|vdp|minitv/tp)/([A-Za-z0-9_-]{8,})`)
var reAmazonData = regexp.MustCompile(`data-video-metadata=["'](\{[^"']+\})["']`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAmazonID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reAmazonID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Amazon из %s", u)
	}
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка Amazon: %w", err)
	}
	dm := reAmazonData.FindSubmatch(page)
	if dm == nil {
		return nil, fmt.Errorf("метаданные видео Amazon %s не найдены", m[1])
	}
	return ParseVideoJSON(dm[1], m[1], u.String())
}

type amazonVideo struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"imageUrl"`
	HLSURL      string  `json:"hlsUrl"`
	MP4URL      string  `json:"mp4Url"`
}

// ParseVideoJSON разбирает JSON видео-метаданных Amazon.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var v amazonVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Amazon: %w", err)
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
		Uploader:    "Amazon",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "amazon",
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
		return nil, fmt.Errorf("потоки Amazon %s не найдены", id)
	}
	return info, nil
}

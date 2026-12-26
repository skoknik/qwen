// Package gmanetwork — экстрактор GMA Network (Филиппины) gmanetwork.com (1-to-1 аналог yt_dlp/extractor/gmanetwork.py).
package gmanetwork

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

func (e *Extractor) Name() string { return "gmanetwork" }

func (e *Extractor) Domains() []string {
	return []string{"gmanetwork.com", "www.gmanetwork.com"}
}

var reGMAID = regexp.MustCompile(`/(?:video|videos|showbiz|news)/[^/]+/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reGMAID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reGMAID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID GMA Network из %s", u)
	}
	apiURL := "https://www.gmanetwork.com/entertainment/tv/api/video/" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("GMA Network API: %w", err)
	}
	return ParseVideoJSON(raw, m[1], u.String())
}

type gmaVideo struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hls_url"`
	MP4URL      string  `json:"mp4_url"`
}

// ParseVideoJSON разбирает JSON видео GMA Network.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var v gmaVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON GMA Network: %w", err)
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
		Uploader:    "GMA Network",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "gmanetwork",
	}
	if v.HLSURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: v.HLSURL, ManifestURL: v.HLSURL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if v.MP4URL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "mp4", URL: v.MP4URL,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки GMA Network %s не найдены", id)
	}
	return info, nil
}

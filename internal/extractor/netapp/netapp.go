// Package netapp — экстрактор NetApp TV tv.netapp.com (1-to-1 аналог yt_dlp/extractor/netapp.py).
package netapp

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

func (e *Extractor) Name() string { return "netapp" }

func (e *Extractor) Domains() []string {
	return []string{"tv.netapp.com", "netapp.com"}
}

var reNetAppID = regexp.MustCompile(`/detail/videos/[^/?#]+/video/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNetAppID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "netapp"
	if m := reNetAppID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://tv.netapp.com/api/v1/videos/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("NetApp: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type netAppVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hls_url"`
	MP4URL      string  `json:"mp4_url"`
}

// ParseVideoJSON разбирает JSON-видео NetApp TV.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v netAppVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON NetApp: %w", err)
	}
	var formats []model.Format
	if v.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "netapp-hls",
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
			ID:       "netapp-mp4",
			URL:      v.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки NetApp %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "NetApp " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "netapp",
		Formats:     formats,
	}, nil
}

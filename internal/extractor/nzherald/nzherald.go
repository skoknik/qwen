// Package nzherald — экстрактор New Zealand Herald nzherald.co.nz (1-to-1 аналог yt_dlp/extractor/nzherald.py).
package nzherald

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

func (e *Extractor) Name() string { return "nzherald" }

func (e *Extractor) Domains() []string {
	return []string{"nzherald.co.nz", "www.nzherald.co.nz"}
}

var reNZHID = regexp.MustCompile(`(?:objectid=|/video/[^/?#]+/)([A-Z0-9]{10,}|\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNZHID.MatchString(u.Path) || reNZHID.MatchString(u.RawQuery)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reNZHID.FindStringSubmatch(u.Path + "?" + u.RawQuery)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID NZHerald из %s", u)
	}
	id := m[1]
	apiURL := "https://www.nzherald.co.nz/api/v1/videos/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("NZHerald API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type nzhResp struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLS         string  `json:"hls"`
	MP4         string  `json:"mp4"`
}

// ParseVideoJSON разбирает JSON видео NZ Herald.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp nzhResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON NZHerald: %w", err)
	}
	id := resp.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.Description,
		Duration:    resp.Duration,
		Thumbnail:   resp.Thumbnail,
		Uploader:    "NZ Herald",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "nzherald",
	}
	if resp.HLS != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      resp.HLS,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if resp.MP4 != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "mp4",
			URL:      resp.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки NZHerald %s не найдены", id)
	}
	return info, nil
}

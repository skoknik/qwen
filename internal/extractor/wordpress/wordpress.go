// Package wordpress — экстрактор WordPress / VideoPress (1-to-1 аналог yt_dlp/extractor/wordpress.py).
package wordpress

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

func (e *Extractor) Name() string { return "wordpress" }

func (e *Extractor) Domains() []string {
	return []string{"videopress.com", "wordpress.com", "video.wordpress.com"}
}

var reVPID = regexp.MustCompile(`/(?:v|embed)/([A-Za-z0-9]{8})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reVPID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reVPID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID VideoPress из %s", u)
	}
	id := m[1]
	apiURL := "https://public-api.wordpress.com/rest/v1.1/videos/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("WordPress VideoPress API: %w", err)
	}
	return ParseVideoPressJSON(raw, id, u.String())
}

type vpResp struct {
	GUID        string  `json:"guid"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	DurationMS  float64 `json:"duration"`
	Poster      string  `json:"poster"`
	Original    string  `json:"original"`
	Files       map[string]struct {
		MP4 string `json:"mp4"`
		HLS string `json:"hls"`
	} `json:"files"`
}

// ParseVideoPressJSON разбирает JSON WordPress VideoPress API.
func ParseVideoPressJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp vpResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON VideoPress: %w", err)
	}
	id := resp.GUID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.Description,
		Duration:    resp.DurationMS / 1000.0,
		Thumbnail:   resp.Poster,
		Uploader:    "WordPress",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "wordpress",
	}
	for label, f := range resp.Files {
		if f.HLS != "" {
			info.Formats = append(info.Formats, model.Format{
				ID:       label + "-hls",
				URL:      f.HLS,
				Ext:      "mp4",
				Protocol: "m3u8",
				HasVideo: true,
				HasAudio: true,
				Quality:  11080,
			})
		}
		if f.MP4 != "" {
			info.Formats = append(info.Formats, model.Format{
				ID:       label + "-mp4",
				URL:      f.MP4,
				Ext:      "mp4",
				Protocol: "https",
				HasVideo: true,
				HasAudio: true,
				Quality:  10720,
			})
		}
	}
	if resp.Original != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "original",
			URL:      resp.Original,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки VideoPress %s не найдены", id)
	}
	return info, nil
}

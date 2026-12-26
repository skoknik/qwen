// Package aparat — экстрактор Aparat aparat.com (1-to-1 аналог yt_dlp/extractor/aparat.py).
package aparat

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

func (e *Extractor) Name() string { return "aparat" }

func (e *Extractor) Domains() []string {
	return []string{"aparat.com", "www.aparat.com"}
}

var reAparatID = regexp.MustCompile(`/(?:v|embed)/([A-Za-z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAparatID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reAparatID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Aparat из %s", u)
	}
	id := m[1]
	apiURL := "https://www.aparat.com/api/fa/v1/video/video/show/videohash/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Aparat API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type aparatResp struct {
	Data struct {
		Attributes struct {
			Title       string  `json:"title"`
			Description string  `json:"description"`
			Duration    float64 `json:"duration"`
			Poster      string  `json:"big_poster"`
			SenderName  string  `json:"sender_name"`
			HLS         string  `json:"file_link_hls"`
			Links       []struct {
				Profile string   `json:"profile"`
				URLs    []string `json:"urls"`
			} `json:"file_link_all"`
		} `json:"attributes"`
	} `json:"data"`
}

// ParseVideoJSON разбирает JSON видео Aparat API.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var resp aparatResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Aparat: %w", err)
	}
	a := resp.Data.Attributes
	info := &model.VideoInfo{
		ID:          id,
		Title:       a.Title,
		Description: a.Description,
		Duration:    a.Duration,
		Thumbnail:   a.Poster,
		Uploader:    a.SenderName,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "aparat",
	}
	if a.HLS != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      a.HLS,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	for i, l := range a.Links {
		if len(l.URLs) == 0 || l.URLs[0] == "" {
			continue
		}
		fid := l.Profile
		if fid == "" {
			fid = fmt.Sprintf("mp4-%d", i)
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fid,
			URL:      l.URLs[0],
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720 - i*50,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Aparat %s не найдены", id)
	}
	return info, nil
}

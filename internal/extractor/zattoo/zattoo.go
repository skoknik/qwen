// Package zattoo — экстрактор Zattoo zattoo.com (1-to-1 аналог yt_dlp/extractor/zattoo.py).
package zattoo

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

func (e *Extractor) Name() string { return "zattoo" }

func (e *Extractor) Domains() []string {
	return []string{"zattoo.com", "www.zattoo.com", "nettv.netcologne.de", "tvonline.ewe.de"}
}

var reZattooPath = regexp.MustCompile(`/(?:live|channels|ondemand/watch)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reZattooPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reZattooPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Zattoo из %s", u)
	}
	id := m[1]
	apiURL := "https://zattoo.com/zapi/watch/live/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Zattoo watch API: %w", err)
	}
	return ParseWatchJSON(raw, id, u.String())
}

type zattooWatchResp struct {
	Success bool `json:"success"`
	Stream  struct {
		WatchURLs []struct {
			URL     string `json:"url"`
			MaxRate int    `json:"maxrate"`
		} `json:"watch_urls"`
		URL string `json:"url"`
	} `json:"stream"`
}

// ParseWatchJSON разбирает ответ zapi/watch Zattoo.
func ParseWatchJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var resp zattooWatchResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Zattoo: %w", err)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      "Zattoo " + id,
		IsLive:     true,
		Uploader:   "Zattoo",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "zattoo",
	}
	for i, wu := range resp.Stream.WatchURLs {
		if wu.URL == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("hls-%d", i),
			URL:      wu.URL,
			Ext:      "mp4",
			Protocol: "m3u8",
			TBR:      float64(wu.MaxRate),
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 && resp.Stream.URL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      resp.Stream.URL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Zattoo %s не найдены", id)
	}
	return info, nil
}

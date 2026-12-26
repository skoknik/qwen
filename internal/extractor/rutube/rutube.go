// Package rutube — экстрактор Rutube (аналог yt_dlp/extractor/rutube.py).
package rutube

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

func (e *Extractor) Name() string      { return "rutube" }
func (e *Extractor) Domains() []string { return []string{"rutube.ru"} }

var reID = regexp.MustCompile(`rutube\.ru/(?:video|shorts|play/embed)/(?:private/)?([0-9a-f]{32})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reID.MatchString(u.String())
}

type playOptionsResp struct {
	Title        string  `json:"title"`
	Description  string  `json:"description"`
	Duration     float64 `json:"duration"` // в миллисекундах
	ThumbnailURL string  `json:"thumbnail_url"`
	Author       struct {
		Name string `json:"name"`
	} `json:"author"`
	VideoBalancer struct {
		M3U8 string `json:"m3u8"`
	} `json:"video_balancer"`
	LiveStreams struct {
		HLS []struct {
			URL string `json:"url"`
		} `json:"hls"`
	} `json:"live_streams"`
	Detail string `json:"detail"`
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reID.FindStringSubmatch(u.String())
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID видео Rutube из %s", u)
	}
	id := m[1]
	apiURL := fmt.Sprintf("https://rutube.ru/api/play/options/%s/?format=json&no_404=true&referer=https://rutube.ru/", id)
	if p := u.Query().Get("p"); p != "" {
		apiURL += "&p=" + url.QueryEscape(p)
	}
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("запрос API Rutube: %w", err)
	}
	return ParsePlayOptions(raw, id)
}

// ParsePlayOptions разбирает JSON /api/play/options/<id>/?format=json.
func ParsePlayOptions(data []byte, id string) (*model.VideoInfo, error) {
	var resp playOptionsResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Rutube: %w", err)
	}
	if resp.Detail != "" && resp.VideoBalancer.M3U8 == "" {
		return nil, fmt.Errorf("rutube: %s", resp.Detail)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.Description,
		URL:         "https://rutube.ru/video/" + id + "/",
		WebpageURL:  "https://rutube.ru/video/" + id + "/",
		Extractor:   "rutube",
		Duration:    resp.Duration / 1000.0,
		Uploader:    resp.Author.Name,
		Thumbnail:   resp.ThumbnailURL,
	}

	if resp.VideoBalancer.M3U8 != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:          "hls-default",
			URL:         resp.VideoBalancer.M3U8,
			ManifestURL: resp.VideoBalancer.M3U8,
			Ext:         "mp4",
			Protocol:    "m3u8",
			HasVideo:    true,
			HasAudio:    true,
			Quality:     10800,
			Label:       "Rutube HLS",
		})
	}
	for i, ls := range resp.LiveStreams.HLS {
		if ls.URL == "" {
			continue
		}
		info.IsLive = true
		info.Formats = append(info.Formats, model.Format{
			ID:          fmt.Sprintf("hls-live-%d", i),
			URL:         ls.URL,
			ManifestURL: ls.URL,
			Ext:         "mp4",
			Protocol:    "m3u8",
			HasVideo:    true,
			HasAudio:    true,
			Quality:     10700,
			Label:       "Rutube Live HLS",
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("rutube: потоки не найдены для %s", id)
	}
	return info, nil
}

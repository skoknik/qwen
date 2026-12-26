// Package tvigle — экстрактор Tvigle (Россия) tvigle.ru (1-to-1 аналог yt_dlp/extractor/tvigle.py).
package tvigle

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

func (e *Extractor) Name() string { return "tvigle" }

func (e *Extractor) Domains() []string {
	return []string{"tvigle.ru", "www.tvigle.ru", "cloud.tvigle.ru"}
}

var reTvigleID = regexp.MustCompile(`/(?:video|embed)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTvigleID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reTvigleID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Tvigle из %s", u)
	}
	apiURL := "https://cloud.tvigle.ru/api/play/video/" + m[1] + "/"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Tvigle API: %w", err)
	}
	return ParsePlayJSON(raw, m[1], u.String())
}

type tvigleResp struct {
	Playlist struct {
		Items []struct {
			ID          int     `json:"id"`
			Title       string  `json:"title"`
			Description string  `json:"description"`
			DurationMS  float64 `json:"durationMilliseconds"`
			Img         string  `json:"img"`
			Videos      struct {
				MP4 map[string]string `json:"mp4"`
				HLS map[string]string `json:"hls"`
			} `json:"videos"`
		} `json:"items"`
	} `json:"playlist"`
}

// ParsePlayJSON разбирает JSON cloud.tvigle.ru API.
func ParsePlayJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp tvigleResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Tvigle: %w", err)
	}
	if len(resp.Playlist.Items) == 0 {
		return nil, fmt.Errorf("плейлист Tvigle пуст")
	}
	item := resp.Playlist.Items[0]
	id := fallbackID
	if item.ID > 0 {
		id = fmt.Sprintf("%d", item.ID)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       item.Title,
		Description: item.Description,
		Duration:    item.DurationMS / 1000.0,
		Thumbnail:   item.Img,
		Uploader:    "Tvigle",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "tvigle",
	}
	for k, u := range item.Videos.HLS {
		if u == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID: "hls-" + k, URL: u, ManifestURL: u,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	for k, u := range item.Videos.MP4 {
		if u == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID: "mp4-" + k, URL: u,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Tvigle %s не найдены", id)
	}
	return info, nil
}

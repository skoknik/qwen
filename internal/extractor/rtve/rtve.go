// Package rtve — экстрактор RTVE Play rtve.es (1-to-1 аналог yt_dlp/extractor/rtve.py).
package rtve

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "rtve" }

func (e *Extractor) Domains() []string {
	return []string{"rtve.es"}
}

var reRTVEID = regexp.MustCompile(`/(?:play/videos|alacarta/videos)/[^/]+/[^/]+/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRTVEID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reRTVEID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID RTVE из %s", u)
	}
	id := m[1]
	apiURL := "https://www.rtve.es/api/videos/" + id + "/config/alacarta_videos.json"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("RTVE API: %w", err)
	}
	return ParseConfigJSON(raw, id, u.String())
}

type rtveConfig struct {
	Page struct {
		Items []struct {
			ID          string `json:"id"`
			LongTitle   string `json:"longTitle"`
			Description string `json:"description"`
			Duration    int    `json:"duration"`
			Thumbnail   string `json:"thumbnail"`
			Qualities   []struct {
				Preset string `json:"preset"`
				URL    string `json:"url"`
			} `json:"qualities"`
		} `json:"items"`
	} `json:"page"`
}

// ParseConfigJSON разбирает JSON-конфиг RTVE Play.
func ParseConfigJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var cfg rtveConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("разбор JSON RTVE: %w", err)
	}
	if len(cfg.Page.Items) == 0 {
		return nil, fmt.Errorf("элемент RTVE %s не найден", fallbackID)
	}
	it := cfg.Page.Items[0]
	id := it.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       it.LongTitle,
		Description: it.Description,
		Duration:    float64(it.Duration) / 1000,
		Thumbnail:   it.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "rtve",
	}
	for i, q := range it.Qualities {
		if q.URL == "" {
			continue
		}
		proto := "https"
		if strings.Contains(q.URL, ".m3u8") {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("rtve-%d-%s", i, q.Preset),
			URL:      q.URL,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
			Label:    q.Preset,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки RTVE %s не найдены", id)
	}
	return info, nil
}

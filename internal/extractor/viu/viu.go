// Package viu — экстрактор Viu viu.com (1-to-1 аналог yt_dlp/extractor/viu.py).
package viu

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

func (e *Extractor) Name() string { return "viu" }

func (e *Extractor) Domains() []string {
	return []string{"viu.com", "www.viu.com"}
}

var reViuID = regexp.MustCompile(`/vod/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reViuID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reViuID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Viu из %s", u)
	}
	id := m[1]
	apiURL := "https://api-gateway-global.viu.com/api/playback/distribute?ccs_product_id=" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Viu playback API: %w", err)
	}
	return ParseStreamJSON(raw, id, u.String())
}

type viuStreamResp struct {
	Data struct {
		Stream struct {
			URL map[string]string `json:"url"`
		} `json:"stream"`
		Title       string `json:"title"`
		Description string `json:"description"`
		Duration    int    `json:"duration"`
	} `json:"data"`
}

// ParseStreamJSON разбирает JSON api-gateway-global.viu.com/api/playback/distribute.
func ParseStreamJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var r viuStreamResp
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON Viu: %w", err)
	}
	title := r.Data.Title
	if title == "" {
		title = "Viu " + id
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: r.Data.Description,
		Duration:    float64(r.Data.Duration),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "viu",
	}
	for res, u := range r.Data.Stream.URL {
		if u == "" {
			continue
		}
		height := 0
		fmt.Sscanf(res, "s%dp", &height)
		info.Formats = append(info.Formats, model.Format{
			ID:       "viu-" + res,
			URL:      u,
			Ext:      "mp4",
			Protocol: "m3u8",
			Height:   height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Viu %s не найдены", id)
	}
	return info, nil
}

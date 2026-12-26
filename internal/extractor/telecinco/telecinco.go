// Package telecinco — экстрактор Telecinco / Mediaset España (1-to-1 аналог yt_dlp/extractor/telecinco.py).
package telecinco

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

func (e *Extractor) Name() string { return "telecinco" }

func (e *Extractor) Domains() []string {
	return []string{"telecinco.es", "www.telecinco.es", "cuatro.com", "www.cuatro.com", "mitele.es", "www.mitele.es"}
}

var reTelecincoID = regexp.MustCompile(`_(MDSVID\d+|18_\d+|[0-9]+)\.html`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTelecincoID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reTelecincoID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Telecinco из %s", u)
	}
	id := m[1]
	apiURL := "https://indalo.mediaset.es/mmc-player/api/mmc/v1/video/" + id + ".json"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Telecinco API: %w", err)
	}
	return ParseMMCJSON(raw, id, u.String())
}

type telecincoResp struct {
	ID       string  `json:"id"`
	Title    string  `json:"title"`
	Duration float64 `json:"duration"`
	Poster   string  `json:"poster"`
	Locations []struct {
		OGC string `json:"ogc"`
		URL string `json:"url"`
	} `json:"locations"`
}

// ParseMMCJSON разбирает JSON Mediaset MMC Player.
func ParseMMCJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp telecincoResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Telecinco: %w", err)
	}
	id := resp.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      resp.Title,
		Duration:   resp.Duration,
		Thumbnail:  resp.Poster,
		Uploader:   "Mediaset España",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "telecinco",
	}
	for i, loc := range resp.Locations {
		if loc.URL == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("hls-%d", i),
			URL:      loc.URL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Telecinco %s не найдены", id)
	}
	return info, nil
}

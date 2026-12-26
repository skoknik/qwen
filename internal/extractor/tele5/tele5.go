// Package tele5 — экстрактор Tele 5 tele5.de (1-to-1 аналог yt_dlp/extractor/tele5.py).
package tele5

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

func (e *Extractor) Name() string { return "tele5" }

func (e *Extractor) Domains() []string {
	return []string{"tele5.de", "www.tele5.de"}
}

var reT5Path = regexp.MustCompile(`/mediathek/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reT5Path.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reT5Path.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Tele 5 из %s", u)
	}
	id := m[1]
	apiURL := "https://www.tele5.de/api/mediathek/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Tele 5 API: %w", err)
	}
	return ParseMediaJSON(raw, id, u.String())
}

type t5Resp struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	HLS         string  `json:"hls"`
	DASH        string  `json:"dash"`
}

// ParseMediaJSON разбирает JSON Tele 5 Mediathek.
func ParseMediaJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp t5Resp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Tele 5: %w", err)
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
		Uploader:    "TELE 5",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "tele5",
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
	if resp.DASH != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "dash",
			URL:      resp.DASH,
			Ext:      "mp4",
			Protocol: "dash",
			HasVideo: true,
			HasAudio: true,
			Quality:  10900,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Tele 5 %s не найдены", id)
	}
	return info, nil
}

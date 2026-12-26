// Package tvn24 — экстрактор TVN24 tvn24.pl (1-to-1 аналог yt_dlp/extractor/tvn24.py).
package tvn24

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

func (e *Extractor) Name() string { return "tvn24" }

func (e *Extractor) Domains() []string {
	return []string{"tvn24.pl", "www.tvn24.pl", "fakty.tvn24.pl", "tvn24.go"}
}

var reTVN24ID = regexp.MustCompile(`,(\d{5,})(?:,\d+)?\.html|(?:/[^/]+)+-(\d{6,})$`)
var reTVN24Quality = regexp.MustCompile(`data-quality=["'](\{[^"']+\})["']`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTVN24ID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reTVN24ID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID TVN24 из %s", u)
	}
	id := m[1]
	if id == "" {
		id = m[2]
	}
	apiURL := "https://tvn24.pl/api/video/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("TVN24 API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type tvn24Resp struct {
	ID          string            `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Duration    float64           `json:"duration"`
	Poster      string            `json:"poster"`
	Formats     map[string]string `json:"formats"`
}

// ParseVideoJSON разбирает JSON видео TVN24.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp tvn24Resp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON TVN24: %w", err)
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
		Thumbnail:   resp.Poster,
		Uploader:    "TVN24",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "tvn24",
	}
	for label, streamURL := range resp.Formats {
		if streamURL == "" {
			continue
		}
		proto := "https"
		if label == "hls" {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       label,
			Label:    label,
			URL:      streamURL,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки TVN24 %s не найдены", id)
	}
	return info, nil
}

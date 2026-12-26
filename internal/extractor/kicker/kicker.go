// Package kicker — экстрактор kicker.de (1-to-1 аналог yt_dlp/extractor/kicker.py).
package kicker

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

func (e *Extractor) Name() string { return "kicker" }

func (e *Extractor) Domains() []string {
	return []string{"kicker.de", "www.kicker.de"}
}

var reKickerID = regexp.MustCompile(`/([0-9]+)/video`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reKickerID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reKickerID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID kicker из %s", u)
	}
	id := m[1]
	apiURL := "https://www.kicker.de/api/video/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("kicker API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type kickerResp struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	HLSURL      string  `json:"hlsUrl"`
	MP4URL      string  `json:"mp4Url"`
}

// ParseVideoJSON разбирает JSON видео kicker.de.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp kickerResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON kicker: %w", err)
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
		Uploader:    "kicker",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "kicker",
	}
	if resp.HLSURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      resp.HLSURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if resp.MP4URL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "mp4",
			URL:      resp.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки kicker %s не найдены", id)
	}
	return info, nil
}

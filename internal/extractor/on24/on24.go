// Package on24 — экстрактор вебинаров ON24 event.on24.com (1-to-1 аналог yt_dlp/extractor/on24.py).
package on24

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "on24" }

func (e *Extractor) Domains() []string {
	return []string{"event.on24.com", "wcc.on24.com"}
}

func (e *Extractor) Accept(u *url.URL) bool {
	return u.Query().Get("eventid") != ""
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("eventid")
	if id == "" {
		return nil, fmt.Errorf("не удалось извлечь eventid ON24 из %s", u)
	}
	apiURL := "https://event.on24.com/apic/util/getEventInfo.json?eventid=" + url.QueryEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("ON24 API: %w", err)
	}
	return ParseEventJSON(raw, id, u.String())
}

type on24Resp struct {
	EventID     string  `json:"eventid"`
	Title       string  `json:"description"`
	Duration    float64 `json:"duration"`
	MediaURL    string  `json:"mediaUrl"`
	HLSURL      string  `json:"hlsUrl"`
}

// ParseEventJSON разбирает JSON вебинара ON24.
func ParseEventJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp on24Resp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON ON24: %w", err)
	}
	id := resp.EventID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      resp.Title,
		Duration:   resp.Duration,
		Uploader:   "ON24",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "on24",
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
	if resp.MediaURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "mp4",
			URL:      resp.MediaURL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки ON24 %s не найдены", id)
	}
	return info, nil
}

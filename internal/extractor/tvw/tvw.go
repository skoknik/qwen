// Package tvw — экстрактор TVW Washington State Public Affairs tvw.org (1-to-1 аналог yt_dlp/extractor/tvw.py).
package tvw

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

func (e *Extractor) Name() string { return "tvw" }

func (e *Extractor) Domains() []string {
	return []string{"tvw.org", "www.tvw.org"}
}

var reEventID = regexp.MustCompile(`/video/([A-Za-z0-9_-]+)|eventID=([A-Za-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reEventID.MatchString(u.Path + "?" + u.RawQuery)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("eventID")
	if id == "" {
		if m := reEventID.FindStringSubmatch(u.Path + "?" + u.RawQuery); m != nil {
			if m[1] != "" {
				id = m[1]
			} else {
				id = m[2]
			}
		}
	}
	if id == "" {
		id = "tvw"
	}
	apiURL := fmt.Sprintf("https://www.tvw.org/api/events/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("TVW: %w", err)
	}
	return ParseEventJSON(raw, id, u.String())
}

type tvwEvent struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLS         string  `json:"hls"`
	MP4         string  `json:"mp4"`
}

// ParseEventJSON разбирает JSON-метаданные заседания TVW.
func ParseEventJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var ev tvwEvent
	if err := json.Unmarshal([]byte(raw), &ev); err != nil {
		return nil, fmt.Errorf("разбор JSON TVW: %w", err)
	}
	var formats []model.Format
	if ev.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "tvw-hls",
			URL:      ev.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if ev.MP4 != "" {
		formats = append(formats, model.Format{
			ID:       "tvw-mp4",
			URL:      ev.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки TVW %s не найдены", id)
	}
	title := ev.Title
	if title == "" {
		title = "TVW " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: ev.Description,
		Duration:    ev.Duration,
		Thumbnail:   ev.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "tvw",
		Formats:     formats,
	}, nil
}

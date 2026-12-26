// Package presstv — экстрактор Press TV presstv.ir (1-to-1 аналог yt_dlp/extractor/presstv.py).
package presstv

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

func (e *Extractor) Name() string { return "presstv" }

func (e *Extractor) Domains() []string {
	return []string{"presstv.ir", "www.presstv.ir", "presstv.co.uk"}
}

var rePressID = regexp.MustCompile(`/Detail/\d{4}/\d{2}/\d{2}/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePressID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "presstv"
	if m := rePressID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.presstv.ir/api/detail/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("PressTV: %w", err)
	}
	return ParseDetailJSON(raw, id, u.String())
}

type pressDetail struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLS         string  `json:"hls"`
	MP4         string  `json:"mp4"`
}

// ParseDetailJSON разбирает JSON-метаданные репортажа Press TV.
func ParseDetailJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var d pressDetail
	if err := json.Unmarshal([]byte(raw), &d); err != nil {
		return nil, fmt.Errorf("разбор JSON PressTV: %w", err)
	}
	var formats []model.Format
	if d.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "press-hls",
			URL:      d.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if d.MP4 != "" {
		formats = append(formats, model.Format{
			ID:       "press-mp4",
			URL:      d.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки PressTV %s не найдены", id)
	}
	title := d.Title
	if title == "" {
		title = "PressTV " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: d.Description,
		Duration:    d.Duration,
		Thumbnail:   d.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "presstv",
		Formats:     formats,
	}, nil
}

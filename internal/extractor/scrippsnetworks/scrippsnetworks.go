// Package scrippsnetworks — экстрактор Scripps Networks (Food Network / Travel Channel / DIY) (1-to-1 аналог yt_dlp/extractor/scrippsnetworks.py).
package scrippsnetworks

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

func (e *Extractor) Name() string { return "scrippsnetworks" }

func (e *Extractor) Domains() []string {
	return []string{"foodnetwork.com", "travelchannel.com", "diynetwork.com", "cookingchanneltv.com"}
}

var reSNPath = regexp.MustCompile(`/videos/([a-z0-9-]+-(\d+))`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSNPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "scripps"
	if m := reSNPath.FindStringSubmatch(u.Path); m != nil {
		id = m[2]
	}
	apiURL := fmt.Sprintf("https://www.foodnetwork.com/api/video/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("ScrippsNetworks: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type snVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLS         string  `json:"hls"`
	MP4         string  `json:"mp4"`
}

// ParseVideoJSON разбирает JSON-метаданные видео Scripps Networks.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v snVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON ScrippsNetworks: %w", err)
	}
	var formats []model.Format
	if v.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "sn-hls",
			URL:      v.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if v.MP4 != "" {
		formats = append(formats, model.Format{
			ID:       "sn-mp4",
			URL:      v.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки ScrippsNetworks %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "ScrippsNetworks " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "scrippsnetworks",
		Formats:     formats,
	}, nil
}

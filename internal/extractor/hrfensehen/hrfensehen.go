// Package hrfensehen — экстрактор hr-fernsehen (Hessischer Rundfunk) hr-fernsehen.de (1-to-1 аналог yt_dlp/extractor/hrfensehen.py).
package hrfensehen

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

func (e *Extractor) Name() string { return "hrfensehen" }

func (e *Extractor) Domains() []string {
	return []string{"hr-fernsehen.de", "www.hr-fernsehen.de", "hessenschau.de", "www.hessenschau.de"}
}

var reHRID = regexp.MustCompile(`/(?:video|sendungen-[^/]+)/[^/]*?(video-\d+)\.html`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reHRID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "hr"
	if m := reHRID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.hr-fernsehen.de/api/video/%s.json", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("hr-fernsehen: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type hrVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	AdaptiveURL string  `json:"adaptiveStreamingUrl"`
	MP4URL      string  `json:"mp4Url"`
}

// ParseVideoJSON разбирает JSON-метаданные видео hr-fernsehen.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v hrVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON hr-fernsehen: %w", err)
	}
	var formats []model.Format
	if v.AdaptiveURL != "" {
		formats = append(formats, model.Format{
			ID:       "hr-hls",
			URL:      v.AdaptiveURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if v.MP4URL != "" {
		formats = append(formats, model.Format{
			ID:       "hr-mp4",
			URL:      v.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки hr-fernsehen %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "hr-fernsehen " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "hrfensehen",
		Formats:     formats,
	}, nil
}

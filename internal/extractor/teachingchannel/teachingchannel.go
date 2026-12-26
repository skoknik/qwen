// Package teachingchannel — экстрактор Teaching Channel teachingchannel.com (1-to-1 аналог yt_dlp/extractor/teachingchannel.py).
package teachingchannel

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

func (e *Extractor) Name() string { return "teachingchannel" }

func (e *Extractor) Domains() []string {
	return []string{"teachingchannel.com", "www.teachingchannel.com", "teachingchannel.org"}
}

var reTCPath = regexp.MustCompile(`/video/([a-z0-9-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTCPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	slug := "teachingchannel"
	if m := reTCPath.FindStringSubmatch(u.Path); m != nil {
		slug = m[1]
	}
	apiURL := fmt.Sprintf("https://www.teachingchannel.com/api/videos/%s", url.PathEscape(slug))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("TeachingChannel: %w", err)
	}
	return ParseVideoJSON(raw, slug, u.String())
}

type tcVideo struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLS         string  `json:"hls"`
	MP4         string  `json:"mp4"`
}

// ParseVideoJSON разбирает JSON-метаданные видеоурока Teaching Channel.
func ParseVideoJSON(raw, slug, pageURL string) (*model.VideoInfo, error) {
	var v tcVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON TeachingChannel: %w", err)
	}
	id := slug
	if v.ID != "" {
		id = v.ID
	}
	var formats []model.Format
	if v.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "tc-hls",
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
			ID:       "tc-mp4",
			URL:      v.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки TeachingChannel %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "Teaching Channel " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "teachingchannel",
		Formats:     formats,
	}, nil
}

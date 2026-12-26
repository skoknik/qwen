// Package islamchannel — экстрактор Islam Channel islamchannel.tv (1-to-1 аналог yt_dlp/extractor/islamchannel.py).
package islamchannel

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

func (e *Extractor) Name() string { return "islamchannel" }

func (e *Extractor) Domains() []string {
	return []string{"islamchannel.tv", "watch.islamchannel.tv"}
}

var reICPath = regexp.MustCompile(`/watch/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reICPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "ic"
	if m := reICPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://watch.islamchannel.tv/api/shows/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("IslamChannel: %w", err)
	}
	return ParseShowJSON(raw, id, u.String())
}

type icShow struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hls_url"`
	MP4URL      string  `json:"mp4_url"`
}

// ParseShowJSON разбирает JSON-метаданные выпуска Islam Channel.
func ParseShowJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var s icShow
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return nil, fmt.Errorf("разбор JSON IslamChannel: %w", err)
	}
	var formats []model.Format
	if s.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "ic-hls",
			URL:      s.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if s.MP4URL != "" {
		formats = append(formats, model.Format{
			ID:       "ic-mp4",
			URL:      s.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки IslamChannel %s не найдены", id)
	}
	title := s.Title
	if title == "" {
		title = "Islam Channel " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: s.Description,
		Duration:    s.Duration,
		Thumbnail:   s.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "islamchannel",
		Formats:     formats,
	}, nil
}

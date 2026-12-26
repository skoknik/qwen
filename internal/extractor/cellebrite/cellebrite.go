// Package cellebrite — экстрактор Cellebrite cellebrite.com (1-to-1 аналог yt_dlp/extractor/cellebrite.py).
package cellebrite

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

func (e *Extractor) Name() string { return "cellebrite" }

func (e *Extractor) Domains() []string {
	return []string{"cellebrite.com", "www.cellebrite.com"}
}

var reCellebriteID = regexp.MustCompile(`/en/([a-zA-Z0-9_-]+)/?$`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCellebriteID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "cellebrite"
	if m := reCellebriteID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://cellebrite.com/api/v1/videos/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Cellebrite: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type cellebriteVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	HLSURL      string  `json:"hls_url"`
	MP4URL      string  `json:"mp4_url"`
}

// ParseVideoJSON разбирает JSON-метаданные видео Cellebrite.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v cellebriteVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Cellebrite: %w", err)
	}
	var formats []model.Format
	if v.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "cellebrite-hls",
			URL:      v.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if v.MP4URL != "" {
		formats = append(formats, model.Format{
			ID:       "cellebrite-mp4",
			URL:      v.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Cellebrite %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "Cellebrite " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "cellebrite",
		Formats:     formats,
	}, nil
}

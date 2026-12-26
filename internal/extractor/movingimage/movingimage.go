// Package movingimage — экстрактор movingimage movingimage.com (1-to-1 аналог yt_dlp/extractor/movingimage.py).
package movingimage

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

func (e *Extractor) Name() string { return "movingimage" }

func (e *Extractor) Domains() []string {
	return []string{"movingimage.com", "e.video-cdn.net"}
}

var reMovingImageID = regexp.MustCompile(`/video/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMovingImageID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "movingimage"
	if m := reMovingImageID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://e.video-cdn.net/v2/embed/%s/metadata.json", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("movingimage: %w", err)
	}
	return ParseMetadataJSON(raw, id, u.String())
}

type miMetadata struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	HLSURL      string  `json:"hls_url"`
	MP4URL      string  `json:"mp4_url"`
}

// ParseMetadataJSON разбирает JSON-метаданные movingimage.
func ParseMetadataJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var m miMetadata
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, fmt.Errorf("разбор JSON movingimage: %w", err)
	}
	var formats []model.Format
	if m.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "mi-hls",
			URL:      m.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if m.MP4URL != "" {
		formats = append(formats, model.Format{
			ID:       "mi-mp4",
			URL:      m.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки movingimage %s не найдены", id)
	}
	title := m.Title
	if title == "" {
		title = "movingimage " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: m.Description,
		Duration:    m.Duration,
		Thumbnail:   m.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "movingimage",
		Formats:     formats,
	}, nil
}

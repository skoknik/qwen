// Package cliprs — экстрактор Clip.rs clip.rs (1-to-1 аналог yt_dlp/extractor/cliprs.py).
package cliprs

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

func (e *Extractor) Name() string { return "cliprs" }

func (e *Extractor) Domains() []string {
	return []string{"clip.rs", "www.clip.rs"}
}

var reClipRSID = regexp.MustCompile(`/([a-zA-Z0-9_-]+)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reClipRSID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "cliprs"
	if m := reClipRSID.FindStringSubmatch(u.Path); m != nil {
		id = m[2]
	}
	apiURL := fmt.Sprintf("https://www.clip.rs/api/video/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Clip.rs: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type clipRSVideo struct {
	Title     string  `json:"title"`
	Duration  float64 `json:"duration"`
	Thumbnail string  `json:"thumbnail"`
	HLSURL    string  `json:"hls_url"`
	MP4URL    string  `json:"mp4_url"`
}

// ParseVideoJSON разбирает JSON-видео Clip.rs.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v clipRSVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Clip.rs: %w", err)
	}
	var formats []model.Format
	if v.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "cliprs-hls",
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
			ID:       "cliprs-mp4",
			URL:      v.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Clip.rs %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "Clip.rs " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Duration:   v.Duration,
		Thumbnail:  v.Thumbnail,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "cliprs",
		Formats:    formats,
	}, nil
}

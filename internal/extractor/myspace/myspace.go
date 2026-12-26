// Package myspace — экстрактор Myspace myspace.com (1-to-1 аналог yt_dlp/extractor/myspace.py).
package myspace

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

func (e *Extractor) Name() string { return "myspace" }

func (e *Extractor) Domains() []string {
	return []string{"myspace.com", "www.myspace.com"}
}

var reMyspaceID = regexp.MustCompile(`/(?:video/[^/]+/|music/song/[^/]+-)(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMyspaceID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "myspace"
	if m := reMyspaceID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://myspace.com/api/media/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("MySpace: %w", err)
	}
	return ParseMediaJSON(raw, id, u.String())
}

type msMedia struct {
	Title       string  `json:"title"`
	Artist      string  `json:"artist"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLS         string  `json:"hls"`
	MP4         string  `json:"mp4"`
	Audio       string  `json:"audio"`
}

// ParseMediaJSON разбирает JSON-метаданные видео/аудио Myspace.
func ParseMediaJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var m msMedia
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, fmt.Errorf("разбор JSON MySpace: %w", err)
	}
	var formats []model.Format
	if m.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "ms-hls",
			URL:      m.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if m.MP4 != "" {
		formats = append(formats, model.Format{
			ID:       "ms-mp4",
			URL:      m.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if m.Audio != "" {
		formats = append(formats, model.Format{
			ID:       "ms-audio",
			URL:      m.Audio,
			Ext:      "m4a",
			Protocol: "https",
			HasAudio: true,
			Quality:  10128,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки MySpace %s не найдены", id)
	}
	title := m.Title
	if title == "" {
		title = "Myspace " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   m.Artist,
		Duration:   m.Duration,
		Thumbnail:  m.Thumbnail,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "myspace",
		Formats:    formats,
	}, nil
}

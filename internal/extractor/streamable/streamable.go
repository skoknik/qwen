// Package streamable — экстрактор Streamable (1-to-1 аналог yt_dlp/extractor/streamable.py).
package streamable

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "streamable" }

func (e *Extractor) Domains() []string {
	return []string{"streamable.com"}
}

var reShortcode = regexp.MustCompile(`^/(?:e/|s/|o/)?([A-Za-z0-9]{4,12})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reShortcode.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reShortcode.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Streamable из %s", u)
	}
	id := m[1]
	raw, err := opts.Client.GetContext(ctx, "https://api.streamable.com/videos/"+id, nil)
	if err != nil {
		return nil, fmt.Errorf("Streamable API: %w", err)
	}
	return ParseAPI(raw, id)
}

type streamableResp struct {
	Title        string `json:"title"`
	ThumbnailURL string `json:"thumbnail_url"`
	Files        map[string]struct {
		URL       string  `json:"url"`
		Width     int     `json:"width"`
		Height    int     `json:"height"`
		Size      int64   `json:"size"`
		Duration  float64 `json:"duration"`
		Bitrate   float64 `json:"bitrate"`
		Framerate float64 `json:"framerate"`
	} `json:"files"`
}

// ParseAPI разбирает JSON ответа api.streamable.com/videos/{id}.
func ParseAPI(data []byte, id string) (*model.VideoInfo, error) {
	var sr streamableResp
	if err := json.Unmarshal(data, &sr); err != nil {
		return nil, fmt.Errorf("разбор JSON Streamable: %w", err)
	}
	title := strings.TrimSpace(sr.Title)
	if title == "" {
		title = "Streamable " + id
	}
	thumb := sr.ThumbnailURL
	if strings.HasPrefix(thumb, "//") {
		thumb = "https:" + thumb
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      title,
		Thumbnail:  thumb,
		URL:        "https://streamable.com/" + id,
		WebpageURL: "https://streamable.com/" + id,
		Extractor:  "streamable",
	}

	for name, f := range sr.Files {
		if f.URL == "" {
			continue
		}
		u := f.URL
		if strings.HasPrefix(u, "//") {
			u = "https:" + u
		}
		if f.Duration > 0 && info.Duration == 0 {
			info.Duration = f.Duration
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       name,
			URL:      u,
			Ext:      "mp4",
			VCodec:   "h264",
			ACodec:   "aac",
			Protocol: "https",
			Width:    f.Width,
			Height:   f.Height,
			FPS:      f.Framerate,
			Filesize: f.Size,
			TBR:      f.Bitrate / 1000.0,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + f.Height + 100,
			Label:    name,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("файлы Streamable %s не найдены", id)
	}
	return info, nil
}

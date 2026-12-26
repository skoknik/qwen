// Package pornhub — экстрактор видеопотоков Pornhub (1-to-1 аналог yt_dlp/extractor/pornhub.py).
package pornhub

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

func (e *Extractor) Name() string { return "pornhub" }

func (e *Extractor) Domains() []string {
	return []string{"pornhub.com", "www.pornhub.com", "pornhub.org", "www.pornhub.org"}
}

var rePHKey = regexp.MustCompile(`viewkey=([a-zA-Z0-9]+)`)
var rePHFlashvars = regexp.MustCompile(`var\s+flashvars_\d+\s*=\s*(\{.*?\});`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePHKey.MatchString(u.RawQuery)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := rePHKey.FindStringSubmatch(u.RawQuery)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь viewkey из %s", u)
	}
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка страницы видео: %w", err)
	}
	fm := rePHFlashvars.FindSubmatch(page)
	if fm == nil {
		return nil, fmt.Errorf("flashvars для %s не найдены", m[1])
	}
	return ParseFlashvarsJSON(fm[1], m[1], u.String())
}

type phFlashvars struct {
	Title            string  `json:"video_title"`
	Duration         float64 `json:"video_duration"`
	ImageURL         string  `json:"image_url"`
	MediaDefinitions []struct {
		Format   string      `json:"format"`
		Quality  interface{} `json:"quality"`
		VideoURL string      `json:"videoUrl"`
	} `json:"mediaDefinitions"`
}

// ParseFlashvarsJSON разбирает JSON flashvars и формирует список форматов.
func ParseFlashvarsJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var fv phFlashvars
	if err := json.Unmarshal(data, &fv); err != nil {
		return nil, fmt.Errorf("разбор flashvars JSON: %w", err)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      fv.Title,
		Duration:   fv.Duration,
		Thumbnail:  fv.ImageURL,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "pornhub",
	}
	for i, md := range fv.MediaDefinitions {
		if md.VideoURL == "" {
			continue
		}
		proto := "https"
		if md.Format == "hls" {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("%s-%d", md.Format, i),
			URL:      md.VideoURL,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("медиапотоки для %s не найдены", id)
	}
	return info, nil
}

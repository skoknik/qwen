// Package youporn — экстрактор YouPorn youporn.com (1-to-1 аналог yt_dlp/extractor/youporn.py).
package youporn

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

func (e *Extractor) Name() string { return "youporn" }

func (e *Extractor) Domains() []string {
	return []string{"youporn.com", "www.youporn.com"}
}

var reYPID = regexp.MustCompile(`/(?:watch|embed)/(\d+)/`)
var reYPMedia = regexp.MustCompile(`mediaDefinition\s*:\s*(\[.+?\])`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reYPID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reYPID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID YouPorn из %s", u)
	}
	id := m[1]
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка YouPorn: %w", err)
	}
	mm := reYPMedia.FindSubmatch(page)
	if mm == nil {
		return nil, fmt.Errorf("mediaDefinition YouPorn %s не найден", id)
	}
	return ParseMediaDefinitions(mm[1], id, u.String())
}

type ypMedia struct {
	Format   string `json:"format"`
	Quality  string `json:"quality"`
	VideoURL string `json:"videoUrl"`
}

// ParseMediaDefinitions разбирает JSON mediaDefinition YouPorn.
func ParseMediaDefinitions(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var defs []ypMedia
	if err := json.Unmarshal(data, &defs); err != nil {
		return nil, fmt.Errorf("разбор JSON YouPorn: %w", err)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      "YouPorn " + id,
		AgeLimit:   18,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "youporn",
	}
	for i, d := range defs {
		if d.VideoURL == "" {
			continue
		}
		proto := "https"
		quality := 10720 - i*50
		if d.Format == "hls" {
			proto = "m3u8"
			quality = 11080
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       d.Format + "-" + d.Quality,
			URL:      d.VideoURL,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  quality,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки YouPorn %s не найдены", id)
	}
	return info, nil
}

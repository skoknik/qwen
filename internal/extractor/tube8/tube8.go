// Package tube8 — экстрактор Tube8 tube8.com (1-to-1 аналог yt_dlp/extractor/tube8.py).
package tube8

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

func (e *Extractor) Name() string { return "tube8" }

func (e *Extractor) Domains() []string {
	return []string{"tube8.com", "www.tube8.com"}
}

var reT8ID = regexp.MustCompile(`/[^/?#]+/[^/?#]+/(\d+)/?`)
var reT8Vars = regexp.MustCompile(`var\s+flashvars\s*=\s*(\{.+?\});`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reT8ID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reT8ID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Tube8 из %s", u)
	}
	id := m[1]
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка Tube8: %w", err)
	}
	vm := reT8Vars.FindSubmatch(page)
	if vm == nil {
		return nil, fmt.Errorf("flashvars Tube8 %s не найден", id)
	}
	return ParseFlashvarsJSON(vm[1], id, u.String())
}

type t8Vars struct {
	VideoTitle      string  `json:"video_title"`
	VideoDuration   float64 `json:"video_duration"`
	ImageURL        string  `json:"image_url"`
	MediaDefinition []struct {
		Format   string `json:"format"`
		Quality  string `json:"quality"`
		VideoURL string `json:"videoUrl"`
	} `json:"mediaDefinition"`
}

// ParseFlashvarsJSON разбирает JSON flashvars Tube8.
func ParseFlashvarsJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var vars t8Vars
	if err := json.Unmarshal(data, &vars); err != nil {
		return nil, fmt.Errorf("разбор JSON Tube8: %w", err)
	}
	title := vars.VideoTitle
	if title == "" {
		title = "Tube8 " + id
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      title,
		Duration:   vars.VideoDuration,
		Thumbnail:  vars.ImageURL,
		AgeLimit:   18,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "tube8",
	}
	for i, d := range vars.MediaDefinition {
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
		return nil, fmt.Errorf("потоки Tube8 %s не найдены", id)
	}
	return info, nil
}

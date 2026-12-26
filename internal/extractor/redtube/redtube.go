// Package redtube — экстрактор RedTube redtube.com (1-to-1 аналог yt_dlp/extractor/redtube.py).
package redtube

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

func (e *Extractor) Name() string { return "redtube" }

func (e *Extractor) Domains() []string {
	return []string{"redtube.com", "www.redtube.com"}
}

var reRTID = regexp.MustCompile(`^/(\d+)(?:/|$)`)
var reRTMedia = regexp.MustCompile(`mediaDefinition\s*:\s*(\[.+?\])`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRTID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reRTID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID RedTube из %s", u)
	}
	id := m[1]
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка RedTube: %w", err)
	}
	mm := reRTMedia.FindSubmatch(page)
	if mm == nil {
		return nil, fmt.Errorf("mediaDefinition RedTube %s не найден", id)
	}
	return ParseMediaDefinitions(mm[1], id, u.String())
}

type rtMedia struct {
	Format   string `json:"format"`
	Quality  string `json:"quality"`
	VideoURL string `json:"videoUrl"`
}

// ParseMediaDefinitions разбирает JSON mediaDefinition RedTube.
func ParseMediaDefinitions(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var defs []rtMedia
	if err := json.Unmarshal(data, &defs); err != nil {
		return nil, fmt.Errorf("разбор JSON RedTube: %w", err)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      "RedTube " + id,
		AgeLimit:   18,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "redtube",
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
		fid := d.Format + "-" + d.Quality
		info.Formats = append(info.Formats, model.Format{
			ID:       fid,
			URL:      d.VideoURL,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  quality,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки RedTube %s не найдены", id)
	}
	return info, nil
}

// Package apa — экстрактор APA Video (Austria Presse Agentur) uvp.apa.at (1-to-1 аналог yt_dlp/extractor/apa.py).
package apa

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

func (e *Extractor) Name() string { return "apa" }

func (e *Extractor) Domains() []string {
	return []string{"uvp.apa.at", "apa.at", "www.apa.at"}
}

var reAPAPath = regexp.MustCompile(`/embed/([a-f0-9-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAPAPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "apa"
	if m := reAPAPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("APA: %w", err)
	}
	return ParseEmbedHTML(htmlDoc, id, u.String())
}

var reAPAConfig = regexp.MustCompile(`(?s)var\s+sources\s*=\s*(\[.*?\]);`)
var reAPATitle = regexp.MustCompile(`<title>([^<]+)</title>`)

type apaSource struct {
	HLS string `json:"hls"`
	MP4 string `json:"mp4"`
}

// ParseEmbedHTML разбирает конфигурацию плеера uvp.apa.at.
func ParseEmbedHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	m := reAPAConfig.FindStringSubmatch(htmlDoc)
	if m == nil {
		return nil, fmt.Errorf("источники APA %s не найдены", id)
	}
	var srcs []apaSource
	if err := json.Unmarshal([]byte(m[1]), &srcs); err != nil {
		return nil, fmt.Errorf("разбор JSON APA: %w", err)
	}
	var formats []model.Format
	for i, s := range srcs {
		if s.HLS != "" {
			formats = append(formats, model.Format{
				ID:       fmt.Sprintf("apa-hls-%d", i),
				URL:      s.HLS,
				Ext:      "m3u8",
				Protocol: "m3u8_native",
				HasVideo: true,
				HasAudio: true,
				Quality:  11080 - i*50,
			})
		}
		if s.MP4 != "" {
			formats = append(formats, model.Format{
				ID:       fmt.Sprintf("apa-mp4-%d", i),
				URL:      s.MP4,
				Ext:      "mp4",
				Protocol: "https",
				HasVideo: true,
				HasAudio: true,
				Quality:  10720 - i*50,
			})
		}
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки APA %s не найдены", id)
	}
	title := "APA " + id
	if tm := reAPATitle.FindStringSubmatch(htmlDoc); tm != nil {
		title = tm[1]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "apa",
		Formats:    formats,
	}, nil
}

// Package canalc2 — экстрактор Canal-C2 canalc2.tv (1-to-1 аналог yt_dlp/extractor/canalc2.py).
package canalc2

import (
	"context"
	"fmt"
	"net/url"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "canalc2" }

func (e *Extractor) Domains() []string {
	return []string{"canalc2.tv", "www.canalc2.tv"}
}

var reC2ID = regexp.MustCompile(`/video/(\d+)`)
var reC2Src = regexp.MustCompile(`file:\s*["'](https?://[^"']+\.(?:mp4|m3u8))["']`)
var reC2Title = regexp.MustCompile(`<h2[^>]*class=["'][^"']*titre[^"']*["'][^>]*>([^<]+)</h2>`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reC2ID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reC2ID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Canal-C2 из %s", u)
	}
	id := m[1]
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка Canal-C2: %w", err)
	}
	return ParseVideoHTML(string(page), id, u.String())
}

// ParseVideoHTML извлекает поток лекции Canal-C2 из HTML страницы.
func ParseVideoHTML(html, id, pageURL string) (*model.VideoInfo, error) {
	title := "Canal-C2 " + id
	if tm := reC2Title.FindStringSubmatch(html); tm != nil {
		title = tm[1]
	}
	matches := reC2Src.FindAllStringSubmatch(html, -1)
	if len(matches) == 0 {
		return nil, fmt.Errorf("потоки Canal-C2 %s не найдены", id)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   "Canal-C2",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "canalc2",
	}
	for i, m := range matches {
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("stream-%d", i),
			URL:      m[1],
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720 - i*50,
		})
	}
	return info, nil
}

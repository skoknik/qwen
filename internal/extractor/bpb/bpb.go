// Package bpb — экстрактор bpb.de (1-to-1 аналог yt_dlp/extractor/bpb.py).
package bpb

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

func (e *Extractor) Name() string { return "bpb" }

func (e *Extractor) Domains() []string {
	return []string{"bpb.de", "www.bpb.de"}
}

var reBPBID = regexp.MustCompile(`/mediathek/(?:video/)?(\d+)`)
var reBPBSrc = regexp.MustCompile(`"(https?://[^"]+\.mp4[^"]*)"`)
var reBPBTitle = regexp.MustCompile(`<meta[^>]+property=["']og:title["'][^>]+content=["']([^"']+)["']`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBPBID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reBPBID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID bpb.de из %s", u)
	}
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка bpb.de: %w", err)
	}
	return ParseHTML(page, m[1], u.String())
}

// ParseHTML извлекает MP4-ссылки со страницы медиатеки bpb.de.
func ParseHTML(html []byte, id, pageURL string) (*model.VideoInfo, error) {
	matches := reBPBSrc.FindAllSubmatch(html, -1)
	if len(matches) == 0 {
		return nil, fmt.Errorf("видеофайлы bpb.de %s не найдены", id)
	}
	title := id
	if tm := reBPBTitle.FindSubmatch(html); tm != nil {
		title = string(tm[1])
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   "bpb.de",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "bpb",
	}
	seen := make(map[string]bool)
	for i, m := range matches {
		src := string(m[1])
		if seen[src] {
			continue
		}
		seen[src] = true
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("mp4-%d", i),
			URL:      src,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	return info, nil
}

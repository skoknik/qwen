// Package tumblr — экстрактор Tumblr tumblr.com (1-to-1 аналог yt_dlp/extractor/tumblr.py).
package tumblr

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "tumblr" }

func (e *Extractor) Domains() []string {
	return []string{"tumblr.com", "www.tumblr.com"}
}

var reTumblrPost = regexp.MustCompile(`/(?:post|video)/(\d+)|/[^/]+/(\d{10,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTumblrPost.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := ""
	if m := reTumblrPost.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	if id == "" {
		return nil, fmt.Errorf("не удалось извлечь ID поста Tumblr из %s", u)
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Tumblr webpage: %w", err)
	}
	return ParseWebpage(htmlDoc, id, u.String())
}

var (
	reTumblrSource = regexp.MustCompile(`<source[^>]+src=["']([^"']+\.(?:mp4|m3u8)[^"']*)["']`)
	reTumblrMedia  = regexp.MustCompile(`https?://va\.media\.tumblr\.com/tumblr_[a-zA-Z0-9_]+\.mp4`)
)

// ParseWebpage извлекает видеопоток со страницы поста Tumblr.
func ParseWebpage(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:          id,
		Title:       extractor.OGSearchTitle(htmlDoc),
		Description: extractor.OGSearchDescription(htmlDoc),
		Thumbnail:   extractor.OGSearchThumbnail(htmlDoc),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "tumblr",
	}
	seen := make(map[string]bool)
	for i, m := range reTumblrSource.FindAllStringSubmatch(htmlDoc, -1) {
		u := m[1]
		if seen[u] {
			continue
		}
		seen[u] = true
		proto := "https"
		if strings.Contains(u, ".m3u8") {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("tumblr-src-%d", i),
			URL:      u,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	for i, u := range reTumblrMedia.FindAllString(htmlDoc, -1) {
		if seen[u] {
			continue
		}
		seen[u] = true
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("tumblr-va-%d", i),
			URL:      u,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("видеопотоки Tumblr %s не найдены", id)
	}
	return info, nil
}

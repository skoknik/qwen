// Package aljazeera — экстрактор Al Jazeera aljazeera.com (1-to-1 аналог yt_dlp/extractor/aljazeera.py).
package aljazeera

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

func (e *Extractor) Name() string { return "aljazeera" }

func (e *Extractor) Domains() []string {
	return []string{"aljazeera.com", "www.aljazeera.com", "aljazeera.net", "www.aljazeera.net"}
}

var reAJPath = regexp.MustCompile(`/(?:program|video|news|features)/\d{4}/\d{1,2}/\d{1,2}/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAJPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reAJPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug Al Jazeera из %s", u)
	}
	slug := m[1]
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Al Jazeera page: %w", err)
	}
	return ParsePageHTML(htmlDoc, slug, u.String())
}

var (
	reAJBrightcove = regexp.MustCompile(`"videoId"\s*:\s*"(\d{10,})"`)
	reAJStream     = regexp.MustCompile(`["'](https?://[^"']+\.(?:m3u8|mp4)[^"']*)["']`)
)

// ParsePageHTML извлекает Brightcove ID или прямой поток Al Jazeera из HTML.
func ParsePageHTML(htmlDoc, slug, pageURL string) (*model.VideoInfo, error) {
	title := extractor.OGSearchTitle(htmlDoc)
	if title == "" {
		title = "Al Jazeera " + slug
	}
	info := &model.VideoInfo{
		ID:          slug,
		Title:       title,
		Description: extractor.OGSearchDescription(htmlDoc),
		Thumbnail:   extractor.OGSearchThumbnail(htmlDoc),
		Uploader:    "Al Jazeera",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "aljazeera",
	}
	if m := reAJStream.FindStringSubmatch(htmlDoc); m != nil {
		proto := "https"
		if regexp.MustCompile(`\.m3u8`).MatchString(m[1]) {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       proto,
			URL:      m[1],
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	} else if m := reAJBrightcove.FindStringSubmatch(htmlDoc); m != nil {
		info.ID = m[1]
		info.Formats = append(info.Formats, model.Format{
			ID:       "brightcove",
			URL:      "https://players.brightcove.net/665003303001/default_default/index.html?videoId=" + m[1],
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("видео Al Jazeera %s не найдено", slug)
	}
	return info, nil
}

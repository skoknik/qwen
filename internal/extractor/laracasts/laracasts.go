// Package laracasts — экстрактор Laracasts laracasts.com (1-to-1 аналог yt_dlp/extractor/laracasts.py).
package laracasts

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

func (e *Extractor) Name() string { return "laracasts" }

func (e *Extractor) Domains() []string {
	return []string{"laracasts.com", "www.laracasts.com"}
}

var reLaracastsPath = regexp.MustCompile(`/series/([^/]+)/episodes/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reLaracastsPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reLaracastsPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь эпизод Laracasts из %s", u)
	}
	series, ep := m[1], m[2]
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Laracasts page: %w", err)
	}
	return ParseEpisodeHTML(htmlDoc, series, ep, u.String())
}

var (
	reLaracastsVimeo = regexp.MustCompile(`"vimeo_id"\s*:\s*"?(\d+)"?`)
	reLaracastsHLS   = regexp.MustCompile(`["'](https?://[^"']+\.(?:m3u8|mp4)[^"']*)["']`)
)

// ParseEpisodeHTML извлекает поток или Vimeo ID со страницы эпизода Laracasts.
func ParseEpisodeHTML(htmlDoc, series, ep, pageURL string) (*model.VideoInfo, error) {
	id := series + "-" + ep
	title := extractor.OGSearchTitle(htmlDoc)
	if title == "" {
		title = "Laracasts " + id
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       title,
		Series:      series,
		Description: extractor.OGSearchDescription(htmlDoc),
		Thumbnail:   extractor.OGSearchThumbnail(htmlDoc),
		Uploader:    "Laracasts",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "laracasts",
	}
	if m := reLaracastsHLS.FindStringSubmatch(htmlDoc); m != nil {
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
	} else if m := reLaracastsVimeo.FindStringSubmatch(htmlDoc); m != nil {
		info.Formats = append(info.Formats, model.Format{
			ID:       "vimeo",
			URL:      "https://player.vimeo.com/video/" + m[1],
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Laracasts %s не найдены", id)
	}
	return info, nil
}

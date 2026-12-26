// Package la7 — экстрактор LA7 la7.it (1-to-1 аналог yt_dlp/extractor/la7.py).
package la7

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

func (e *Extractor) Name() string { return "la7" }

func (e *Extractor) Domains() []string {
	return []string{"la7.it", "www.la7.it", "tg.la7.it"}
}

var reLA7ID = regexp.MustCompile(`/(?:video|rivedila7)/[^/]+-(\d+)(?:\.html)?|/(\d{6,})$`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reLA7ID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "la7"
	if m := reLA7ID.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("LA7 webpage: %w", err)
	}
	return ParseWebpage(htmlDoc, id, u.String())
}

var (
	reLA7M3U8 = regexp.MustCompile(`https?://[^"'\\]+\.m3u8[^"'\\]*`)
	reLA7MP4  = regexp.MustCompile(`https?://[^"'\\]+\.mp4[^"'\\]*`)
)

// ParseWebpage извлекает потоки HLS/MP4 со страницы LA7.
func ParseWebpage(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:          id,
		Title:       extractor.OGSearchTitle(htmlDoc),
		Description: extractor.OGSearchDescription(htmlDoc),
		Thumbnail:   extractor.OGSearchThumbnail(htmlDoc),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "la7",
	}
	if m3u8 := reLA7M3U8.FindString(htmlDoc); m3u8 != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "la7-hls",
			URL:      m3u8,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if mp4 := reLA7MP4.FindString(htmlDoc); mp4 != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "la7-mp4",
			URL:      mp4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки LA7 %s не найдены", id)
	}
	return info, nil
}

// Package cspan — экстрактор C-SPAN c-span.org (1-to-1 аналог yt_dlp/extractor/cspan.py).
package cspan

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

func (e *Extractor) Name() string { return "cspan" }

func (e *Extractor) Domains() []string {
	return []string{"c-span.org", "www.c-span.org"}
}

var reCSPANID = regexp.MustCompile(`/(?:video|program)/\?(\d+-\d+)|/(?:video|program)/[^/]+/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCSPANID.MatchString(u.RequestURI())
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := ""
	if m := reCSPANID.FindStringSubmatch(u.RequestURI()); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	if id == "" {
		return nil, fmt.Errorf("не удалось извлечь ID C-SPAN из %s", u)
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("C-SPAN webpage: %w", err)
	}
	return ParseWebpage(htmlDoc, id, u.String())
}

var reCSPANHLS = regexp.MustCompile(`https?://[^"'\\]+\.m3u8[^"'\\]*`)

// ParseWebpage извлекает метаданные и HLS-поток со страницы C-SPAN.
func ParseWebpage(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:          id,
		Title:       extractor.OGSearchTitle(htmlDoc),
		Description: extractor.OGSearchDescription(htmlDoc),
		Thumbnail:   extractor.OGSearchThumbnail(htmlDoc),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "cspan",
	}
	if m3u8 := reCSPANHLS.FindString(htmlDoc); m3u8 != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "cspan-hls",
			URL:      m3u8,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки C-SPAN %s не найдены", id)
	}
	return info, nil
}

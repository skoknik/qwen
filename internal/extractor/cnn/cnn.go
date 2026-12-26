// Package cnn — экстрактор CNN Video (1-to-1 аналог yt_dlp/extractor/cnn.py).
package cnn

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

func (e *Extractor) Name() string { return "cnn" }

func (e *Extractor) Domains() []string {
	return []string{"cnn.com", "edition.cnn.com"}
}

var (
	reCNNVideoPath = regexp.MustCompile(`^/videos?/`)
	reHLSURL       = regexp.MustCompile(`https?://[^"'\\\s]+\.m3u8[^"'\\\s]*`)
	reMP4URL       = regexp.MustCompile(`https?://[^"'\\\s]+\.mp4[^"'\\\s]*`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCNNVideoPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	body, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка страницы CNN: %w", err)
	}
	id := strings.Trim(u.Path, "/")
	return ParseHTML(body, id, u.String())
}

// ParseHTML извлекает видеопотоки HLS/MP4 и OpenGraph-метаданные со страницы CNN.
func ParseHTML(body, id, pageURL string) (*model.VideoInfo, error) {
	title := extractor.OGSearchTitle(body)
	if title == "" {
		title = "CNN " + id
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: extractor.OGSearchDescription(body),
		Thumbnail:   extractor.OGSearchThumbnail(body),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "cnn",
	}
	seen := map[string]bool{}
	for i, u := range reHLSURL.FindAllString(body, 5) {
		if seen[u] {
			continue
		}
		seen[u] = true
		info.Formats = append(info.Formats, model.Format{
			ID:          fmt.Sprintf("hls-%d", i),
			URL:         u,
			ManifestURL: u,
			Ext:         "mp4",
			Protocol:    "m3u8",
			HasVideo:    true,
			HasAudio:    true,
			Quality:     10800,
			Label:       "HLS",
		})
	}
	for i, u := range reMP4URL.FindAllString(body, 5) {
		if seen[u] {
			continue
		}
		seen[u] = true
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("mp4-%d", i),
			URL:      u,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
			Label:    "MP4",
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("видеопотоки CNN не найдены")
	}
	return info, nil
}

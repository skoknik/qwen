// Package crtvg — экстрактор CRTVG (Галисия) crtvg.es (1-to-1 аналог yt_dlp/extractor/crtvg.py).
package crtvg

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

func (e *Extractor) Name() string { return "crtvg" }

func (e *Extractor) Domains() []string {
	return []string{"crtvg.es", "www.crtvg.es", "agalega.gal"}
}

var reCRTVGID = regexp.MustCompile(`/tvg/a-carta/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCRTVGID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reCRTVGID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug CRTVG из %s", u)
	}
	body, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("CRTVG HTML: %w", err)
	}
	return ParsePageHTML(body, m[1], u.String())
}

var (
	reCRTVGTitle = regexp.MustCompile(`<meta[^>]+property="og:title"[^>]+content="([^"]+)"`)
	reCRTVGThumb = regexp.MustCompile(`<meta[^>]+property="og:image"[^>]+content="([^"]+)"`)
	reCRTVGStream = regexp.MustCompile(`https?://[^"'\s]+\.(?:m3u8|mp4)(?:\?[^"'\s]*)?`)
)

// ParsePageHTML извлекает метаданные и HLS/MP4 поток из HTML страницы CRTVG.
func ParsePageHTML(html []byte, id, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:         id,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "crtvg",
	}
	if m := reCRTVGTitle.FindSubmatch(html); m != nil {
		info.Title = string(m[1])
	}
	if m := reCRTVGThumb.FindSubmatch(html); m != nil {
		info.Thumbnail = string(m[1])
	}
	matches := reCRTVGStream.FindAllString(string(html), -1)
	seen := map[string]bool{}
	for i, streamURL := range matches {
		if seen[streamURL] {
			continue
		}
		seen[streamURL] = true
		proto := "https"
		if regexp.MustCompile(`\.m3u8`).MatchString(streamURL) {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fmt.Sprintf("crtvg-%d", i), URL: streamURL, ManifestURL: streamURL,
			Ext: "mp4", Protocol: proto, HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки CRTVG %s не найдены", id)
	}
	return info, nil
}

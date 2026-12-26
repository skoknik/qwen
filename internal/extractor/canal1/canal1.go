// Package canal1 — экстрактор Canal 1 (Колумбия) canal1.com.co (1-to-1 аналог yt_dlp/extractor/canal1.py).
package canal1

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

func (e *Extractor) Name() string { return "canal1" }

func (e *Extractor) Domains() []string {
	return []string{"canal1.com.co", "www.canal1.com.co"}
}

var (
	reCanal1Path  = regexp.MustCompile(`^/[^/]+/[^/]+`)
	reCanal1Title = regexp.MustCompile(`<meta[^>]+property="og:title"[^>]+content="([^"]+)"`)
	reCanal1Thumb = regexp.MustCompile(`<meta[^>]+property="og:image"[^>]+content="([^"]+)"`)
	reCanal1Media = regexp.MustCompile(`"(https?://[^"\\]+(?:\.m3u8|\.mp4)[^"\\]*)"`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCanal1Path.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	raw, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("Canal 1 HTML: %w", err)
	}
	slug := strings.Trim(u.Path, "/")
	if idx := strings.LastIndex(slug, "/"); idx >= 0 {
		slug = slug[idx+1:]
	}
	return ParsePageHTML(string(raw), slug, u.String())
}

// ParsePageHTML извлекает метаданные и потоки видео со страницы Canal 1.
func ParsePageHTML(html, fallbackID, pageURL string) (*model.VideoInfo, error) {
	title := fallbackID
	if m := reCanal1Title.FindStringSubmatch(html); m != nil {
		title = m[1]
	}
	var thumb string
	if m := reCanal1Thumb.FindStringSubmatch(html); m != nil {
		thumb = m[1]
	}
	info := &model.VideoInfo{
		ID:         fallbackID,
		Title:      title,
		Thumbnail:  thumb,
		Uploader:   "Canal 1",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "canal1",
	}
	seen := make(map[string]bool)
	for i, m := range reCanal1Media.FindAllStringSubmatch(html, -1) {
		mediaURL := m[1]
		if seen[mediaURL] {
			continue
		}
		seen[mediaURL] = true
		proto := "https"
		manifest := ""
		quality := 10720
		if strings.Contains(mediaURL, ".m3u8") {
			proto = "m3u8"
			manifest = mediaURL
			quality = 10800
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fmt.Sprintf("stream-%d", i), URL: mediaURL, ManifestURL: manifest,
			Ext: "mp4", Protocol: proto, HasVideo: true, HasAudio: true, Quality: quality,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Canal 1 %s не найдены", fallbackID)
	}
	return info, nil
}

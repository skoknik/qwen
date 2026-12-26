// Package detik — экстрактор 20Detik (Индонезия) 20.detik.com (1-to-1 аналог yt_dlp/extractor/detik.py).
package detik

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

func (e *Extractor) Name() string { return "detik" }

func (e *Extractor) Domains() []string {
	return []string{"20.detik.com", "detik.com", "www.detik.com"}
}

var (
	reDetikID    = regexp.MustCompile(`/(\d{6,})(?:/|$)`)
	reDetikTitle = regexp.MustCompile(`<meta[^>]+property="og:title"[^>]+content="([^"]+)"`)
	reDetikThumb = regexp.MustCompile(`<meta[^>]+property="og:image"[^>]+content="([^"]+)"`)
	reDetikMedia = regexp.MustCompile(`videoUrl\s*[:=]\s*['"](https?://[^'"]+(?:\.m3u8|\.mp4)[^'"]*)['"]`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDetikID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reDetikID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID 20Detik из %s", u)
	}
	raw, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("20Detik HTML: %w", err)
	}
	return ParsePageHTML(string(raw), m[1], u.String())
}

// ParsePageHTML извлекает видеопоток со страницы 20.detik.com.
func ParsePageHTML(html, videoID, pageURL string) (*model.VideoInfo, error) {
	title := "20Detik " + videoID
	if m := reDetikTitle.FindStringSubmatch(html); m != nil {
		title = m[1]
	}
	var thumb string
	if m := reDetikThumb.FindStringSubmatch(html); m != nil {
		thumb = m[1]
	}
	info := &model.VideoInfo{
		ID:         videoID,
		Title:      title,
		Thumbnail:  thumb,
		Uploader:   "20Detik",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "detik",
	}
	if m := reDetikMedia.FindStringSubmatch(html); m != nil {
		proto := "https"
		manifest := ""
		if len(m[1]) >= 5 && m[1][len(m[1])-5:] == ".m3u8" {
			proto = "m3u8"
			manifest = m[1]
		}
		info.Formats = append(info.Formats, model.Format{
			ID: "stream", URL: m[1], ManifestURL: manifest,
			Ext: "mp4", Protocol: proto, HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("поток 20Detik %s не найден", videoID)
	}
	return info, nil
}

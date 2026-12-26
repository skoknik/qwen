// Package mit — экстрактор MIT TechTV / MIT OCW techtv.mit.edu & ocw.mit.edu (1-to-1 аналог yt_dlp/extractor/mit.py).
package mit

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

func (e *Extractor) Name() string { return "mit" }

func (e *Extractor) Domains() []string {
	return []string{"techtv.mit.edu", "ocw.mit.edu", "video.mit.edu"}
}

var reMITID = regexp.MustCompile(`/(?:videos|embeds|resources)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMITID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reMITID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID MIT из %s", u)
	}
	id := m[1]
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("MIT webpage: %w", err)
	}
	return ParseWebpage(htmlDoc, id, u.String())
}

var (
	reMITMP4 = regexp.MustCompile(`https?://[^"'\\]+\.mp4[^"'\\]*`)
	reMITM3U = regexp.MustCompile(`https?://[^"'\\]+\.m3u8[^"'\\]*`)
)

// ParseWebpage извлекает видео-лекцию со страниц MIT TechTV и MIT OpenCourseWare.
func ParseWebpage(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:          id,
		Title:       extractor.OGSearchTitle(htmlDoc),
		Description: extractor.OGSearchDescription(htmlDoc),
		Thumbnail:   extractor.OGSearchThumbnail(htmlDoc),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "mit",
	}
	seen := make(map[string]bool)
	for i, u := range reMITM3U.FindAllString(htmlDoc, -1) {
		if seen[u] {
			continue
		}
		seen[u] = true
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("mit-hls-%d", i),
			URL:      u,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	for i, u := range reMITMP4.FindAllString(htmlDoc, -1) {
		if seen[u] {
			continue
		}
		seen[u] = true
		q := 10720
		if strings.Contains(u, "360") {
			q = 10360
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("mit-mp4-%d", i),
			URL:      u,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  q,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки MIT %s не найдены", id)
	}
	return info, nil
}

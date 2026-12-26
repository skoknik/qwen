// Package kickstarter — экстрактор Kickstarter kickstarter.com/projects (1-to-1 аналог yt_dlp/extractor/kickstarter.py).
package kickstarter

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

func (e *Extractor) Name() string { return "kickstarter" }

func (e *Extractor) Domains() []string {
	return []string{"kickstarter.com", "www.kickstarter.com"}
}

var reKickstarterPath = regexp.MustCompile(`/projects/([^/]+)/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reKickstarterPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reKickstarterPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь путь проекта Kickstarter из %s", u)
	}
	id := m[2]
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Kickstarter webpage: %w", err)
	}
	return ParseWebpage(htmlDoc, id, u.String())
}

var (
	reKSHLS  = regexp.MustCompile(`https?://[^"'\\]+\.m3u8[^"'\\]*`)
	reKSHigh = regexp.MustCompile(`https?://[^"'\\]+video-h264_(?:high|base)\.mp4[^"'\\]*`)
)

// ParseWebpage извлекает презентационное видео проекта Kickstarter.
func ParseWebpage(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:          id,
		Title:       extractor.OGSearchTitle(htmlDoc),
		Description: extractor.OGSearchDescription(htmlDoc),
		Thumbnail:   extractor.OGSearchThumbnail(htmlDoc),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "kickstarter",
	}
	if m3u8 := reKSHLS.FindString(htmlDoc); m3u8 != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "ks-hls",
			URL:      m3u8,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	seen := make(map[string]bool)
	for i, u := range reKSHigh.FindAllString(htmlDoc, -1) {
		if seen[u] {
			continue
		}
		seen[u] = true
		q := 10480
		if strings.Contains(u, "_high") {
			q = 10720
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("ks-mp4-%d", i),
			URL:      u,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  q,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("видео проекта Kickstarter %s не найдено", id)
	}
	return info, nil
}

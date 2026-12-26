// Package reuters — экстрактор Reuters reuters.com (1-to-1 аналог yt_dlp/extractor/reuters.py).
package reuters

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "reuters" }

func (e *Extractor) Domains() []string {
	return []string{"reuters.com"}
}

var (
	reReutersPath = regexp.MustCompile(`/(?:video|world|business|technology)/`)
	reFusionMeta  = regexp.MustCompile(`(?s)Fusion\.globalContent\s*=\s*(\{.*?\});`)
	reReutersM3U8 = regexp.MustCompile(`https?://[^"'\s]+\.(?:m3u8|mp4)[^"'\s]*`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reReutersPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка страницы reuters.com: %w", err)
	}
	return ParsePage(page, u.String())
}

// ParsePage извлекает метаданные и потоки видео из Fusion.globalContent на reuters.com.
func ParsePage(page []byte, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:         "reuters",
		Title:      "Reuters Video",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "reuters",
	}
	if m := reFusionMeta.FindSubmatch(page); m != nil {
		var root map[string]any
		if json.Unmarshal(m[1], &root) == nil {
			if id, ok := root["id"].(string); ok && id != "" {
				info.ID = id
			}
			if title, ok := root["title"].(string); ok && title != "" {
				info.Title = title
			}
			collectReutersStreams(root, info)
		}
	}
	if len(info.Formats) == 0 {
		for i, m := range reReutersM3U8.FindAllSubmatch(page, 4) {
			link := string(m[0])
			proto := "https"
			if strings.Contains(link, ".m3u8") {
				proto = "m3u8"
			}
			info.Formats = append(info.Formats, model.Format{
				ID:       fmt.Sprintf("reuters-%d", i),
				URL:      link,
				Ext:      "mp4",
				Protocol: proto,
				HasVideo: true,
				HasAudio: true,
				Quality:  10720,
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Reuters не найдены на %s", pageURL)
	}
	return info, nil
}

func collectReutersStreams(v any, info *model.VideoInfo) {
	switch cur := v.(type) {
	case map[string]any:
		if u, ok := cur["url"].(string); ok && (strings.Contains(u, ".m3u8") || strings.Contains(u, ".mp4")) {
			proto := "https"
			if strings.Contains(u, ".m3u8") {
				proto = "m3u8"
			}
			info.Formats = append(info.Formats, model.Format{
				ID:       fmt.Sprintf("stream-%d", len(info.Formats)),
				URL:      u,
				Ext:      "mp4",
				Protocol: proto,
				HasVideo: true,
				HasAudio: true,
				Quality:  10720,
			})
		}
		for _, child := range cur {
			collectReutersStreams(child, info)
		}
	case []any:
		for _, item := range cur {
			collectReutersStreams(item, info)
		}
	}
}

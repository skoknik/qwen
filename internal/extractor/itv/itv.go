// Package itv — экстрактор ITVX / ITV itv.com (1-to-1 аналог yt_dlp/extractor/itv.py).
package itv

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "itv" }

func (e *Extractor) Domains() []string {
	return []string{"itv.com"}
}

var (
	reITVPath  = regexp.MustCompile(`/watch/[^/]+/([a-zA-Z0-9]+)`)
	reNextData = regexp.MustCompile(`(?s)<script[^>]+id=["']__NEXT_DATA__["'][^>]*>(.*?)</script>`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reITVPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reITVPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID ITVX из %s", u)
	}
	id := m[1]
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка страницы itv.com: %w", err)
	}
	return ParsePage(page, id, u.String())
}

// ParsePage разбирает __NEXT_DATA__ или JSON плейлиста ITVX.
func ParsePage(page []byte, id, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:         id,
		Title:      "ITV " + id,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "itv",
	}
	if m := reNextData.FindSubmatch(page); m != nil {
		var root map[string]any
		if json.Unmarshal(m[1], &root) == nil {
			walkITV(root, info)
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки ITV %s не найдены", id)
	}
	return info, nil
}

func walkITV(v any, info *model.VideoInfo) {
	switch cur := v.(type) {
	case map[string]any:
		if t, ok := cur["programmeTitle"].(string); ok && t != "" {
			info.Title = t
		}
		if pl, ok := cur["playlistUrl"].(string); ok && pl != "" {
			info.Formats = append(info.Formats, model.Format{
				ID:       fmt.Sprintf("hls-%d", len(info.Formats)),
				URL:      pl,
				Ext:      "mp4",
				Protocol: "m3u8",
				HasVideo: true,
				HasAudio: true,
				Quality:  11080,
			})
		}
		for _, child := range cur {
			walkITV(child, info)
		}
	case []any:
		for _, item := range cur {
			walkITV(item, info)
		}
	}
}
